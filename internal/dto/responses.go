package dto

import (
	"time"

	"github.com/google/uuid"
)

type UserResponse struct {
	ID              uuid.UUID `json:"id"`
	Username        string    `json:"username"`
	Email           string    `json:"email"`
	DefaultCurrency string    `json:"defaultCurrency"`
	Theme           string    `json:"theme"`
}

type AccountResponse struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name"`
	Type           string    `json:"type"`
	Currency       string    `json:"currency"`
	Icon           string    `json:"icon"`
	Color          string    `json:"color"`
	Balance        float64   `json:"balance"`
	InitialBalance float64   `json:"initialBalance"`
	Note           string    `json:"note"`
}

type CategoryResponse struct {
	ID         uuid.UUID  `json:"id"`
	ParentID   *uuid.UUID `json:"parentId,omitempty"`
	Name       string     `json:"name"`
	Type       string     `json:"type"`
	Icon       string     `json:"icon"`
	Color      string     `json:"color"`
	ColorClass string     `json:"colorClass"`
	SortOrder  int        `json:"sortOrder"`
	Note       string     `json:"note"`
	IsSystem   bool       `json:"isSystem"`
}

type PresetCategoryGroupResponse struct {
	CategoryResponse
	Children []CategoryResponse `json:"children"`
}

type TagResponse struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Color string    `json:"color"`
}

type TransactionResponse struct {
	ID              uuid.UUID         `json:"id"`
	Type            string            `json:"type"`
	Amount          float64           `json:"amount"`
	Currency        string            `json:"currency"`
	Account         AccountResponse   `json:"account"`
	TargetAccount   *AccountResponse  `json:"targetAccount,omitempty"`
	Category        CategoryResponse  `json:"category"`
	Date            time.Time         `json:"date"`
	Note            string            `json:"note"`
	Tags            []TagResponse     `json:"tags"`
	CreatedAt       time.Time         `json:"createdAt"`
}

type ScheduledTransactionResponse struct {
	ID              uuid.UUID         `json:"id"`
	Name            string            `json:"name"`
	Type            string            `json:"type"`
	Amount          float64           `json:"amount"`
	Currency        string            `json:"currency"`
	Account         AccountResponse   `json:"account"`
	TargetAccount   *AccountResponse  `json:"targetAccount,omitempty"`
	Category        CategoryResponse  `json:"category"`
	Note            string            `json:"note"`
	Frequency       string            `json:"frequency"`
	NextRun         time.Time         `json:"nextRun"`
	LastRun         *time.Time        `json:"lastRun,omitempty"`
	IsActive        bool              `json:"isActive"`
}

type GoalResponse struct {
	ID            uuid.UUID  `json:"id"`
	Name          string     `json:"name"`
	Description   string     `json:"description"`
	Category      string     `json:"category"`
	TargetAmount  float64    `json:"targetAmount"`
	CurrentAmount float64    `json:"currentAmount"`
	Currency      string     `json:"currency"`
	TargetDate    *time.Time `json:"targetDate"`
	Priority      int        `json:"priority"`
	Status        string     `json:"status"`
	Note          string     `json:"note"`
	// Computed fields
	Progress      float64    `json:"progress"`       // percentage 0–100
	Remaining     float64    `json:"remaining"`      // targetAmount - currentAmount
	MonthlyNeeded float64    `json:"monthlyNeeded"`  // remaining / months_left (0 if no targetDate or past)
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
}

type BudgetResponse struct {
	ID           uuid.UUID        `json:"id"`
	Category     CategoryResponse `json:"category"`
	Amount       float64          `json:"amount"`
	Currency     string           `json:"currency"`
	Year         int              `json:"year"`
	Note         string           `json:"note"`
	CreatedAt    time.Time        `json:"createdAt"`
	UpdatedAt    time.Time        `json:"updatedAt"`
}

// BudgetSummaryItem is one row in the /budgets/summary response.
type BudgetSummaryItem struct {
	BudgetID      *uuid.UUID       `json:"budgetId"`      // nil if no budget set
	Category      CategoryResponse `json:"category"`
	BudgetAmount  float64          `json:"budgetAmount"`
	SpentAmount   float64          `json:"spentAmount"`
	Remaining     float64          `json:"remaining"`
	Progress      float64          `json:"progress"`      // 0–100+
	Status        string           `json:"status"`        // ok | warning | exceeded
	MonthlyBudget float64          `json:"monthlyBudget"` // amount/12
	MonthlySpent  float64          `json:"monthlySpent"`  // spentAmount/12
}

type BudgetSummaryResponse struct {
	Year          int                 `json:"year"`
	Items         []BudgetSummaryItem `json:"items"`
	TotalBudget   float64             `json:"totalBudget"`
	TotalSpent    float64             `json:"totalSpent"`
	TotalRemaining float64            `json:"totalRemaining"`
}

// ── Financial Health ──────────────────────────────────────────────────────────

type RatioItem struct {
	Value  float64 `json:"value"`
	Ideal  string  `json:"ideal"`
	Status string  `json:"status"` // good | warning | poor
	Label  string  `json:"label"`
	Note   string  `json:"note"`
}

type FinancialHealthResponse struct {
	Year             int       `json:"year"`
	NetWorth         float64   `json:"netWorth"`
	TotalAssets      float64   `json:"totalAssets"`
	TotalLiabilities float64   `json:"totalLiabilities"`
	MonthlyIncome    float64   `json:"monthlyIncome"`    // avg income last 3 months
	MonthlyExpense   float64   `json:"monthlyExpense"`   // avg expense last 3 months
	MonthlyCicilan   float64   `json:"monthlyCicilan"`   // sum of active scheduled expenses
	Ratios           struct {
		Liquidity    RatioItem `json:"liquidity"`
		Savings      RatioItem `json:"savings"`
		DebtToAsset  RatioItem `json:"debtToAsset"`
		DebtRepayment RatioItem `json:"debtRepayment"`
		Solvability  RatioItem `json:"solvability"`
	} `json:"ratios"`
}

// ── Transaction Summary ───────────────────────────────────────────────────────

type MonthlyTotals struct {
	Year    int     `json:"year"`
	Month   int     `json:"month"`
	Label   string  `json:"label"` // "Jan", "Feb", ...
	Income  float64 `json:"income"`
	Expense float64 `json:"expense"`
}

type TransactionSummaryResponse struct {
	TotalIncome  float64         `json:"totalIncome"`
	TotalExpense float64         `json:"totalExpense"`
	NetFlow      float64         `json:"netFlow"`
	Monthly      []MonthlyTotals `json:"monthly"` // last 12 months
}

type TemplateResponse struct {
	ID              uuid.UUID        `json:"id"`
	TemplateName    string           `json:"templateName"`
	Type            string           `json:"type"`
	Amount          *float64         `json:"amount"`
	Account         AccountResponse  `json:"account"`
	TargetAccount   *AccountResponse `json:"targetAccount,omitempty"`
	Category        CategoryResponse `json:"category"`
	Note            string           `json:"note"`
	Tags            []TagResponse    `json:"tags"`
	CreatedAt       time.Time        `json:"createdAt"`
	UpdatedAt       time.Time        `json:"updatedAt"`
}
