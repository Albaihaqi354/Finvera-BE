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

type BudgetService interface {
	CreateBudget(userID uuid.UUID, req dto.CreateBudgetRequest) (*dto.BudgetResponse, error)
	GetBudgets(userID uuid.UUID, year int) ([]dto.BudgetResponse, error)
	GetSummary(userID uuid.UUID, year int) (*dto.BudgetSummaryResponse, error)
	UpdateBudget(userID, budgetID uuid.UUID, req dto.UpdateBudgetRequest) (*dto.BudgetResponse, error)
	DeleteBudget(userID, budgetID uuid.UUID) error
}

type budgetService struct {
	repo         repository.BudgetRepository
	categoryRepo repository.CategoryRepository
}

func NewBudgetService(repo repository.BudgetRepository, categoryRepo repository.CategoryRepository) BudgetService {
	return &budgetService{repo: repo, categoryRepo: categoryRepo}
}

func mapBudgetToResponse(b *models.Budget) *dto.BudgetResponse {
	return &dto.BudgetResponse{
		ID:        b.ID,
		Category:  *mapCategoryToResponse(&b.Category),
		Amount:    b.Amount,
		Currency:  b.Currency,
		Year:      b.Year,
		Note:      b.Note,
		CreatedAt: b.CreatedAt,
		UpdatedAt: b.UpdatedAt,
	}
}

func budgetStatus(progress float64) string {
	switch {
	case progress >= 100:
		return "exceeded"
	case progress >= 80:
		return "warning"
	default:
		return "ok"
	}
}

func (s *budgetService) CreateBudget(userID uuid.UUID, req dto.CreateBudgetRequest) (*dto.BudgetResponse, error) {
	// Prevent duplicate budget for same category+year
	existing, err := s.repo.GetByUserCategoryYear(userID, req.CategoryID, req.Year)
	if err == nil && existing != nil {
		return nil, errors.New("budget already exists for this category and year")
	}

	// Validate category ownership
	cat, err := s.categoryRepo.GetByID(req.CategoryID)
	if err != nil {
		return nil, errors.New("category not found")
	}
	if cat.UserID != nil && *cat.UserID != userID {
		return nil, errors.New("unauthorized: category does not belong to user")
	}

	currency := req.Currency
	if currency == "" {
		currency = "IDR"
	}

	budget := &models.Budget{
		UserID:     userID,
		CategoryID: req.CategoryID,
		Amount:     req.Amount,
		Currency:   currency,
		Year:       req.Year,
		Note:       req.Note,
	}
	if err := s.repo.Create(budget); err != nil {
		return nil, err
	}

	// Reload with preloaded category
	loaded, err := s.repo.GetByID(budget.ID)
	if err != nil {
		return nil, err
	}
	return mapBudgetToResponse(loaded), nil
}

func (s *budgetService) GetBudgets(userID uuid.UUID, year int) ([]dto.BudgetResponse, error) {
	budgets, err := s.repo.GetByUserAndYear(userID, year)
	if err != nil {
		return nil, err
	}
	out := make([]dto.BudgetResponse, 0, len(budgets))
	for i := range budgets {
		out = append(out, *mapBudgetToResponse(&budgets[i]))
	}
	return out, nil
}

func (s *budgetService) GetSummary(userID uuid.UUID, year int) (*dto.BudgetSummaryResponse, error) {
	budgets, err := s.repo.GetByUserAndYear(userID, year)
	if err != nil {
		return nil, err
	}

	spentMap, err := s.repo.SumSpentByCategory(userID, year)
	if err != nil {
		return nil, err
	}

	currentYear := time.Now().Year()
	currentMonth := int(time.Now().Month())
	monthsElapsed := 12
	if year == currentYear {
		monthsElapsed = currentMonth
	}
	if monthsElapsed < 1 {
		monthsElapsed = 1
	}

	items := make([]dto.BudgetSummaryItem, 0, len(budgets))
	var totalBudget, totalSpent float64

	for i := range budgets {
		b := &budgets[i]
		spent := spentMap[b.CategoryID]
		remaining := math.Max(b.Amount-spent, 0)
		var progress float64
		if b.Amount > 0 {
			progress = math.Round((spent/b.Amount)*10000) / 100 // 2 decimal places
		}
		id := b.ID
		items = append(items, dto.BudgetSummaryItem{
			BudgetID:      &id,
			Category:      *mapCategoryToResponse(&b.Category),
			BudgetAmount:  b.Amount,
			SpentAmount:   spent,
			Remaining:     remaining,
			Progress:      progress,
			Status:        budgetStatus(progress),
			MonthlyBudget: math.Round(b.Amount / 12),
			MonthlySpent:  math.Round(spent / float64(monthsElapsed)),
		})
		totalBudget += b.Amount
		totalSpent += spent
	}

	return &dto.BudgetSummaryResponse{
		Year:           year,
		Items:          items,
		TotalBudget:    totalBudget,
		TotalSpent:     totalSpent,
		TotalRemaining: math.Max(totalBudget-totalSpent, 0),
	}, nil
}

func (s *budgetService) UpdateBudget(userID, budgetID uuid.UUID, req dto.UpdateBudgetRequest) (*dto.BudgetResponse, error) {
	budget, err := s.repo.GetByID(budgetID)
	if err != nil {
		return nil, err
	}
	if budget.UserID != userID {
		return nil, errors.New("unauthorized: budget does not belong to user")
	}
	budget.Amount = req.Amount
	if req.Currency != "" {
		budget.Currency = req.Currency
	}
	budget.Note = req.Note
	if err := s.repo.Update(budget); err != nil {
		return nil, err
	}
	loaded, err := s.repo.GetByID(budgetID)
	if err != nil {
		return nil, err
	}
	return mapBudgetToResponse(loaded), nil
}

func (s *budgetService) DeleteBudget(userID, budgetID uuid.UUID) error {
	budget, err := s.repo.GetByID(budgetID)
	if err != nil {
		return err
	}
	if budget.UserID != userID {
		return errors.New("unauthorized: budget does not belong to user")
	}
	return s.repo.Delete(budgetID)
}
