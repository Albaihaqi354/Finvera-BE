package service

import (
	"errors"
	"math"
	"time"

	"finvera-be/internal/dto"
	"finvera-be/internal/models"
	"finvera-be/internal/repository"

	"github.com/google/uuid"
)

type GoalService interface {
	CreateGoal(userID uuid.UUID, req dto.CreateGoalRequest) (*dto.GoalResponse, error)
	GetGoals(userID uuid.UUID, page, limit int, status string) ([]dto.GoalResponse, int64, error)
	GetGoalByID(userID, goalID uuid.UUID) (*dto.GoalResponse, error)
	UpdateGoal(userID, goalID uuid.UUID, req dto.UpdateGoalRequest) (*dto.GoalResponse, error)
	DepositGoal(userID, goalID uuid.UUID, req dto.DepositGoalRequest) (*dto.GoalResponse, error)
	DeleteGoal(userID, goalID uuid.UUID) error
}

type goalService struct {
	repo repository.GoalRepository
}

func NewGoalService(repo repository.GoalRepository) GoalService {
	return &goalService{repo: repo}
}

// ── mapper ────────────────────────────────────────────────────────────────────

func mapGoalToResponse(g *models.FinancialGoal) *dto.GoalResponse {
	if g == nil {
		return nil
	}

	var progress float64
	if g.TargetAmount > 0 {
		progress = math.Min((g.CurrentAmount/g.TargetAmount)*100, 100)
	}
	remaining := math.Max(g.TargetAmount-g.CurrentAmount, 0)

	var monthlyNeeded float64
	if g.TargetDate != nil && !g.TargetDate.IsZero() {
		now := time.Now()
		months := monthsBetween(now, *g.TargetDate)
		if months > 0 && remaining > 0 {
			monthlyNeeded = remaining / float64(months)
		}
	}

	return &dto.GoalResponse{
		ID:            g.ID,
		Name:          g.Name,
		Description:   g.Description,
		Category:      g.Category,
		TargetAmount:  g.TargetAmount,
		CurrentAmount: g.CurrentAmount,
		Currency:      g.Currency,
		TargetDate:    g.TargetDate,
		Priority:      g.Priority,
		Status:        g.Status,
		Note:          g.Note,
		Progress:      math.Round(progress*100) / 100,
		Remaining:     remaining,
		MonthlyNeeded: math.Round(monthlyNeeded),
		CreatedAt:     g.CreatedAt,
		UpdatedAt:     g.UpdatedAt,
	}
}

func monthsBetween(from, to time.Time) int {
	if to.Before(from) {
		return 0
	}
	years := to.Year() - from.Year()
	months := int(to.Month()) - int(from.Month())
	total := years*12 + months
	if to.Day() > from.Day() {
		total++
	}
	return total
}

// ── parseDateString ───────────────────────────────────────────────────────────

func parseDateString(s *string) (*time.Time, error) {
	if s == nil || *s == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", *s)
	if err != nil {
		return nil, errors.New("targetDate must be in YYYY-MM-DD format")
	}
	return &t, nil
}

// ── service methods ───────────────────────────────────────────────────────────

func (s *goalService) CreateGoal(userID uuid.UUID, req dto.CreateGoalRequest) (*dto.GoalResponse, error) {
	targetDate, err := parseDateString(req.TargetDate)
	if err != nil {
		return nil, err
	}

	currency := req.Currency
	if currency == "" {
		currency = "IDR"
	}
	category := req.Category
	if category == "" {
		category = "other"
	}
	priority := req.Priority
	if priority == 0 {
		priority = 2
	}

	goal := &models.FinancialGoal{
		UserID:        userID,
		Name:          req.Name,
		Description:   req.Description,
		Category:      category,
		TargetAmount:  req.TargetAmount,
		CurrentAmount: req.CurrentAmount,
		Currency:      currency,
		TargetDate:    targetDate,
		Priority:      priority,
		Status:        "active",
		Note:          req.Note,
	}

	if err := s.repo.Create(goal); err != nil {
		return nil, err
	}
	return mapGoalToResponse(goal), nil
}

func (s *goalService) GetGoals(userID uuid.UUID, page, limit int, status string) ([]dto.GoalResponse, int64, error) {
	goals, total, err := s.repo.GetByUserID(userID, page, limit, status)
	if err != nil {
		return nil, 0, err
	}
	out := make([]dto.GoalResponse, 0, len(goals))
	for i := range goals {
		out = append(out, *mapGoalToResponse(&goals[i]))
	}
	return out, total, nil
}

func (s *goalService) GetGoalByID(userID, goalID uuid.UUID) (*dto.GoalResponse, error) {
	goal, err := s.repo.GetByID(goalID)
	if err != nil {
		return nil, err
	}
	if goal.UserID != userID {
		return nil, errors.New("unauthorized: goal does not belong to user")
	}
	return mapGoalToResponse(goal), nil
}

func (s *goalService) UpdateGoal(userID, goalID uuid.UUID, req dto.UpdateGoalRequest) (*dto.GoalResponse, error) {
	goal, err := s.repo.GetByID(goalID)
	if err != nil {
		return nil, err
	}
	if goal.UserID != userID {
		return nil, errors.New("unauthorized: goal does not belong to user")
	}

	targetDate, err := parseDateString(req.TargetDate)
	if err != nil {
		return nil, err
	}

	goal.Name = req.Name
	goal.Description = req.Description
	if req.Category != "" {
		goal.Category = req.Category
	}
	goal.TargetAmount = req.TargetAmount
	goal.CurrentAmount = req.CurrentAmount
	if req.Currency != "" {
		goal.Currency = req.Currency
	}
	goal.TargetDate = targetDate
	if req.Priority != 0 {
		goal.Priority = req.Priority
	}
	if req.Status != "" {
		goal.Status = req.Status
	}
	goal.Note = req.Note

	// Auto-complete when target reached
	if goal.CurrentAmount >= goal.TargetAmount && goal.Status == "active" {
		goal.Status = "completed"
	}

	if err := s.repo.Update(goal); err != nil {
		return nil, err
	}
	return mapGoalToResponse(goal), nil
}

func (s *goalService) DepositGoal(userID, goalID uuid.UUID, req dto.DepositGoalRequest) (*dto.GoalResponse, error) {
	goal, err := s.repo.GetByID(goalID)
	if err != nil {
		return nil, err
	}
	if goal.UserID != userID {
		return nil, errors.New("unauthorized: goal does not belong to user")
	}

	goal.CurrentAmount += req.Amount
	if goal.CurrentAmount < 0 {
		goal.CurrentAmount = 0
	}

	// Auto-complete
	if goal.CurrentAmount >= goal.TargetAmount && goal.Status == "active" {
		goal.Status = "completed"
	}

	if err := s.repo.Update(goal); err != nil {
		return nil, err
	}
	return mapGoalToResponse(goal), nil
}

func (s *goalService) DeleteGoal(userID, goalID uuid.UUID) error {
	goal, err := s.repo.GetByID(goalID)
	if err != nil {
		return err
	}
	if goal.UserID != userID {
		return errors.New("unauthorized: goal does not belong to user")
	}
	return s.repo.Delete(goalID)
}
