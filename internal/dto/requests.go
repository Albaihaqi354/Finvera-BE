package dto

import (
	"time"

	"github.com/google/uuid"
)

// ── Auth ──────────────────────────────────────────────────────────────────────

type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Email    string `json:"email"    binding:"required,email,max=255"`
	Password string `json:"password" binding:"required,min=8,max=128"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UpdateUserRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Email    string `json:"email"    binding:"required,email,max=255"`
}

type UpdateSettingsRequest struct {
	DefaultCurrency string `json:"defaultCurrency" binding:"omitempty,max=10"`
	Theme           string `json:"theme"           binding:"omitempty,oneof=light dark system"`
}

// ── Account ───────────────────────────────────────────────────────────────────

type CreateAccountRequest struct {
	Name           string  `json:"name"           binding:"required,max=100"`
	Type           string  `json:"type"           binding:"required,oneof=asset liability"`
	Currency       string  `json:"currency"       binding:"max=10"`
	Icon           string  `json:"icon"           binding:"max=100"`
	Color          string  `json:"color"          binding:"max=20"`
	InitialBalance float64 `json:"initialBalance"`
	Note           string  `json:"note"           binding:"max=500"`
}

type UpdateAccountRequest struct {
	Name           string  `json:"name"           binding:"required,max=100"`
	Type           string  `json:"type"           binding:"required,oneof=asset liability"`
	Currency       string  `json:"currency"       binding:"max=10"`
	Icon           string  `json:"icon"           binding:"max=100"`
	Color          string  `json:"color"          binding:"max=20"`
	InitialBalance float64 `json:"initialBalance"`
	Note           string  `json:"note"           binding:"max=500"`
}

// ── Category ──────────────────────────────────────────────────────────────────

type CreateCategoryRequest struct {
	Name      string `json:"name"      binding:"required,max=100"`
	Type      string `json:"type"      binding:"required,oneof=income expense transfer"`
	Icon      string `json:"icon"      binding:"max=100"`
	Color     string `json:"color"     binding:"max=20"`
	SortOrder int    `json:"sortOrder"`
	Note      string `json:"note"      binding:"max=500"`
}

type UpdateCategoryRequest struct {
	Name      string `json:"name"      binding:"required,max=100"`
	Type      string `json:"type"      binding:"required,oneof=income expense transfer"`
	Icon      string `json:"icon"      binding:"max=100"`
	Color     string `json:"color"     binding:"max=20"`
	SortOrder int    `json:"sortOrder"`
	Note      string `json:"note"      binding:"max=500"`
}

// ── Tag ───────────────────────────────────────────────────────────────────────

type CreateTagRequest struct {
	Name  string `json:"name"  binding:"required,max=100"`
	Color string `json:"color" binding:"max=20"`
}

type UpdateTagRequest struct {
	Name  string `json:"name"  binding:"required,max=100"`
	Color string `json:"color" binding:"max=20"`
}

// ── Transaction ───────────────────────────────────────────────────────────────
// TransactionRequest is shared by both Create and Update to eliminate duplication (DRY).
// The handler maps this to the service layer.
type TransactionRequest struct {
	Type            string      `json:"type"            binding:"required,oneof=income expense transfer"`
	Amount          float64     `json:"amount"          binding:"required,gt=0"`
	AccountID       uuid.UUID   `json:"accountId"       binding:"required"`
	TargetAccountID *uuid.UUID  `json:"targetAccountId"`
	CategoryID      uuid.UUID   `json:"categoryId"      binding:"required"`
	Date            time.Time   `json:"date"            binding:"required"`
	Note            string      `json:"note"            binding:"max=500"`
	TagIDs          []uuid.UUID `json:"tagIds"`
}

// CreateTransactionRequest and UpdateTransactionRequest are type aliases for
// TransactionRequest so existing swagger docs and callers are unaffected.
type CreateTransactionRequest = TransactionRequest
type UpdateTransactionRequest = TransactionRequest

// ── Scheduled Transaction ─────────────────────────────────────────────────────

type CreateScheduledRequest struct {
	Name            string     `json:"name"            binding:"required,max=100"`
	Type            string     `json:"type"            binding:"required,oneof=income expense transfer"`
	Amount          float64    `json:"amount"          binding:"required,gt=0"`
	AccountID       uuid.UUID  `json:"accountId"       binding:"required"`
	TargetAccountID *uuid.UUID `json:"targetAccountId"`
	CategoryID      uuid.UUID  `json:"categoryId"      binding:"required"`
	Note            string     `json:"note"            binding:"max=500"`
	Frequency       string     `json:"frequency"       binding:"required,oneof=daily weekly monthly yearly"`
	NextRun         time.Time  `json:"nextRun"         binding:"required"`
	IsActive        bool       `json:"isActive"`
}

type UpdateScheduledRequest struct {
	Name            string     `json:"name"            binding:"required,max=100"`
	Type            string     `json:"type"            binding:"required,oneof=income expense transfer"`
	Amount          float64    `json:"amount"          binding:"required,gt=0"`
	AccountID       uuid.UUID  `json:"accountId"       binding:"required"`
	TargetAccountID *uuid.UUID `json:"targetAccountId"`
	CategoryID      uuid.UUID  `json:"categoryId"      binding:"required"`
	Note            string     `json:"note"            binding:"max=500"`
	Frequency       string     `json:"frequency"       binding:"required,oneof=daily weekly monthly yearly"`
	NextRun         time.Time  `json:"nextRun"         binding:"required"`
	IsActive        bool       `json:"isActive"`
}

// ── Financial Goal ────────────────────────────────────────────────────────────

type CreateGoalRequest struct {
	Name          string   `json:"name"          binding:"required,max=150"`
	Description   string   `json:"description"   binding:"max=500"`
	Category      string   `json:"category"      binding:"omitempty,oneof=emergency_fund vacation wedding vehicle house education retirement business other"`
	TargetAmount  float64  `json:"targetAmount"  binding:"required,gt=0"`
	CurrentAmount float64  `json:"currentAmount" binding:"min=0"`
	Currency      string   `json:"currency"      binding:"omitempty,max=10"`
	TargetDate    *string  `json:"targetDate"`  // "YYYY-MM-DD" or null
	Priority      int      `json:"priority"     binding:"omitempty,oneof=1 2 3"`
	Note          string   `json:"note"         binding:"max=500"`
}

type UpdateGoalRequest struct {
	Name          string   `json:"name"          binding:"required,max=150"`
	Description   string   `json:"description"   binding:"max=500"`
	Category      string   `json:"category"      binding:"omitempty,oneof=emergency_fund vacation wedding vehicle house education retirement business other"`
	TargetAmount  float64  `json:"targetAmount"  binding:"required,gt=0"`
	CurrentAmount float64  `json:"currentAmount" binding:"min=0"`
	Currency      string   `json:"currency"      binding:"omitempty,max=10"`
	TargetDate    *string  `json:"targetDate"`
	Priority      int      `json:"priority"     binding:"omitempty,oneof=1 2 3"`
	Status        string   `json:"status"       binding:"omitempty,oneof=active completed cancelled"`
	Note          string   `json:"note"         binding:"max=500"`
}

// DepositGoalRequest lets the frontend update CurrentAmount directly
// (positive = add, negative = subtract).
type DepositGoalRequest struct {
	Amount float64 `json:"amount" binding:"required"`
}

// ── Budget ────────────────────────────────────────────────────────────────────

type CreateBudgetRequest struct {
	CategoryID uuid.UUID `json:"categoryId" binding:"required"`
	Amount     float64   `json:"amount"     binding:"required,gt=0"`
	Currency   string    `json:"currency"   binding:"omitempty,max=10"`
	Year       int       `json:"year"       binding:"required,min=2000,max=2200"`
	Note       string    `json:"note"       binding:"max=500"`
}

type UpdateBudgetRequest struct {
	Amount   float64 `json:"amount"   binding:"required,gt=0"`
	Currency string  `json:"currency" binding:"omitempty,max=10"`
	Note     string  `json:"note"     binding:"max=500"`
}

// ── Change Password ───────────────────────────────────────────────────────────

type ChangePasswordRequest struct {
	CurrentPassword string `json:"currentPassword" binding:"required"`
	NewPassword     string `json:"newPassword"     binding:"required,min=8,max=128"`
}

// ── Template ──────────────────────────────────────────────────────────────────

type CreateTemplateRequest struct {
	TemplateName    string      `json:"templateName"    binding:"required,max=150"`
	Type            string      `json:"type"            binding:"required,oneof=income expense transfer"`
	Amount          *float64    `json:"amount"`          // optional
	AccountID       uuid.UUID   `json:"accountId"       binding:"required"`
	TargetAccountID *uuid.UUID  `json:"targetAccountId"`
	CategoryID      uuid.UUID   `json:"categoryId"      binding:"required"`
	Note            string      `json:"note"            binding:"max=500"`
	TagIDs          []uuid.UUID `json:"tagIds"`
}

type UpdateTemplateRequest struct {
	TemplateName    string      `json:"templateName"    binding:"required,max=150"`
	Type            string      `json:"type"            binding:"required,oneof=income expense transfer"`
	Amount          *float64    `json:"amount"`
	AccountID       uuid.UUID   `json:"accountId"       binding:"required"`
	TargetAccountID *uuid.UUID  `json:"targetAccountId"`
	CategoryID      uuid.UUID   `json:"categoryId"      binding:"required"`
	Note            string      `json:"note"            binding:"max=500"`
	TagIDs          []uuid.UUID `json:"tagIds"`
}
