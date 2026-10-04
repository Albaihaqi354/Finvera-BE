package service

import (
	"testing"
	"time"

	"finvera-be/internal/dto"
	"finvera-be/internal/models"
	"finvera-be/internal/repository"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type TestUser struct {
	ID           uuid.UUID `gorm:"primaryKey"`
	Username     string
	Email        string
	PasswordHash string
}

func (TestUser) TableName() string {
	return "users"
}

type TestAccount struct {
	ID             uuid.UUID `gorm:"primaryKey"`
	UserID         uuid.UUID
	Name           string
	Type           string
	Currency       string
	Balance        float64
	InitialBalance float64
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      gorm.DeletedAt
}

func (TestAccount) TableName() string {
	return "accounts"
}

type TestCategory struct {
	ID        uuid.UUID `gorm:"primaryKey"`
	Name      string
	Type      string
	UserID    *uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt
}

func (TestCategory) TableName() string {
	return "categories"
}

type TestTag struct {
	ID     uuid.UUID `gorm:"primaryKey"`
	UserID uuid.UUID
	Name   string
}

func (TestTag) TableName() string {
	return "tags"
}

type TestTransaction struct {
	ID              uuid.UUID `gorm:"primaryKey"`
	UserID          uuid.UUID
	AccountID       uuid.UUID
	TargetAccountID *uuid.UUID
	CategoryID      uuid.UUID
	Type            string
	Amount          float64
	Currency        string
	Date            time.Time
	Note            string
	GeoLat          *float64
	GeoLng          *float64
	GeoName         string
	Tags            []TestTag `gorm:"many2many:transaction_tags;foreignKey:ID;joinForeignKey:transaction_id;references:ID;joinReferences:tag_id"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       gorm.DeletedAt
}

func (TestTransaction) TableName() string {
	return "transactions"
}

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to open sqlite memory db: %v", err)
	}

	err = db.AutoMigrate(
		&TestUser{},
		&TestAccount{},
		&TestCategory{},
		&TestTag{},
		&TestTransaction{},
	)
	if err != nil {
		t.Fatalf("Failed to migrate test tables: %v", err)
	}

	return db
}

func TestTransactionBalanceAtomic(t *testing.T) {
	db := setupTestDB(t)

	userID := uuid.New()
	user := TestUser{
		ID:           userID,
		Username:     "testuser",
		Email:        "test@example.com",
		PasswordHash: "hashed",
	}
	db.Create(&user)

	accountID := uuid.New()
	account := TestAccount{
		ID:             accountID,
		UserID:         userID,
		Name:           "Cash",
		Type:           "asset",
		Currency:       "IDR",
		Balance:        1000.0,
		InitialBalance: 1000.0,
	}
	db.Create(&account)

	categoryID := uuid.New()
	category := TestCategory{
		ID:     categoryID,
		Name:   "Food",
		Type:   "expense",
		UserID: &userID,
	}
	db.Create(&category)

	txRepo := repository.NewTransactionRepository(db)
	accRepo := repository.NewAccountRepository(db)
	catRepo := repository.NewCategoryRepository(db)
	tagRepo := repository.NewTagRepository(db)

	svc := NewTransactionService(txRepo, accRepo, catRepo, tagRepo)

	// 1. Create expense transaction of 200
	req := dto.TransactionRequest{
		Type:       "expense",
		Amount:     200.0,
		AccountID:  accountID,
		CategoryID: categoryID,
		Date:       time.Now(),
		Note:       "Lunch",
	}

	res, err := svc.CreateTransaction(userID, req)
	if err != nil {
		t.Fatalf("CreateTransaction failed: %v", err)
	}

	// Verify account balance became 800 (1000 - 200)
	var reloadedAcc models.Account
	db.First(&reloadedAcc, "id = ?", accountID)
	if reloadedAcc.Balance != 800.0 {
		t.Errorf("Expected balance 800.0 after expense, got %f", reloadedAcc.Balance)
	}

	// 2. Delete transaction (should revert balance back to 1000)
	err = svc.DeleteTransaction(userID, res.ID)
	if err != nil {
		t.Fatalf("DeleteTransaction failed: %v", err)
	}

	db.First(&reloadedAcc, "id = ?", accountID)
	if reloadedAcc.Balance != 1000.0 {
		t.Errorf("Expected reverted balance 1000.0, got %f", reloadedAcc.Balance)
	}
}
