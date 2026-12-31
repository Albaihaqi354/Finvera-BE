package cron

import (
	"finvera-be/internal/dto"
	"finvera-be/internal/models"
	"finvera-be/internal/service"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CronService struct {
	scheduler *cron.Cron
	db        *gorm.DB
	txService service.TransactionService
	mutex     sync.Mutex
}

func NewCronService(db *gorm.DB, txService service.TransactionService) *CronService {
	scheduler := cron.New()
	return &CronService{
		scheduler: scheduler,
		db:        db,
		txService: txService,
	}
}

func (s *CronService) Start() {
	// Run immediately on startup to catch any scheduled transactions
	// that were missed while the server was down (e.g. restart during the day).
	go func() {
		log.Println("Cron Service: running startup catch-up for missed scheduled transactions...")
		s.ProcessScheduledTransactions()
		log.Println("Cron Service: startup catch-up complete")
	}()

	_, err := s.scheduler.AddFunc("1 0 * * *", s.ProcessScheduledTransactions)
	if err != nil {
		log.Printf("Error scheduling ProcessScheduledTransactions: %v", err)
	}

	s.scheduler.Start()
	log.Println("Cron Service started")
}

func (s *CronService) Stop() {
	ctx := s.scheduler.Stop()
	<-ctx.Done()
	log.Println("Cron Service stopped")
}

func (s *CronService) ProcessScheduledTransactions() {
	// Prevent overlapping runs on the same instance
	s.mutex.Lock()
	defer s.mutex.Unlock()

	now := time.Now()
	var scheduled []models.ScheduledTransaction

	if err := s.db.Where("is_active = ? AND next_run <= ?", true, now).Find(&scheduled).Error; err != nil {
		log.Printf("Error finding scheduled transactions: %v", err)
		return
	}

	for _, st := range scheduled {
		s.executeScheduled(st, now)
	}
}

func (s *CronService) executeScheduled(st models.ScheduledTransaction, runTime time.Time) {
	// Execute within a database transaction to ensure atomicity
	err := s.db.Transaction(func(tx *gorm.DB) error {
		// Ensure we lock this row so other instances don't process it concurrently
		var lockedSt models.ScheduledTransaction
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&lockedSt, "id = ?", st.ID).Error; err != nil {
			return err
		}

		if !lockedSt.IsActive || lockedSt.NextRun.After(runTime) {
			// Already processed by another instance or deactivated
			return nil
		}

		// Calculate NextRun
		var nextRun time.Time
		switch lockedSt.Frequency {
		case "daily":
			nextRun = lockedSt.NextRun.AddDate(0, 0, 1)
		case "weekly":
			nextRun = lockedSt.NextRun.AddDate(0, 0, 7)
		case "monthly":
			nextRun = lockedSt.NextRun.AddDate(0, 1, 0)
		case "yearly":
			nextRun = lockedSt.NextRun.AddDate(1, 0, 0)
		default:
			nextRun = lockedSt.NextRun.AddDate(0, 0, 1)
		}

		// Update NextRun and LastRun FIRST. If this fails, transaction rolls back.
		lockedSt.NextRun = nextRun
		lockedSt.LastRun = &runTime
		if err := tx.Save(&lockedSt).Error; err != nil {
			return err
		}

		// Reuse the active DB transaction so NextRun update and transaction creation are atomic
		req := dto.CreateTransactionRequest{
			Type:            lockedSt.Type,
			Amount:          lockedSt.Amount,
			AccountID:       lockedSt.AccountID,
			TargetAccountID: lockedSt.TargetAccountID,
			CategoryID:      lockedSt.CategoryID,
			Date:            runTime,
			Note:            lockedSt.Note + " (Auto-generated)",
			TagIDs:          []uuid.UUID{},
		}

		_, err := s.txService.CreateTransactionWithTx(tx, lockedSt.UserID, req)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		log.Printf("Failed to execute scheduled transaction %s: %v", st.ID, err)
	} else {
		log.Printf("Successfully executed and updated scheduled transaction %s", st.ID)
	}
}
