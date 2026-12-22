package repository

import (
	"finvera-be/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BudgetRepository interface {
	Create(budget *models.Budget) error
	GetByUserAndYear(userID uuid.UUID, year int) ([]models.Budget, error)
	GetByID(id uuid.UUID) (*models.Budget, error)
	GetByUserCategoryYear(userID, categoryID uuid.UUID, year int) (*models.Budget, error)
	Update(budget *models.Budget) error
	Delete(id uuid.UUID) error
	// SumSpentByCategory returns total expense amount per categoryID for a user in a given year.
	SumSpentByCategory(userID uuid.UUID, year int) (map[uuid.UUID]float64, error)
}

type budgetRepository struct {
	db *gorm.DB
}

func NewBudgetRepository(db *gorm.DB) BudgetRepository {
	return &budgetRepository{db: db}
}

func (r *budgetRepository) Create(budget *models.Budget) error {
	return r.db.Create(budget).Error
}

func (r *budgetRepository) GetByUserAndYear(userID uuid.UUID, year int) ([]models.Budget, error) {
	var budgets []models.Budget
	err := r.db.
		Where("user_id = ? AND year = ?", userID, year).
		Preload("Category").
		Order("created_at asc").
		Find(&budgets).Error
	return budgets, err
}

func (r *budgetRepository) GetByID(id uuid.UUID) (*models.Budget, error) {
	var budget models.Budget
	err := r.db.Preload("Category").First(&budget, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &budget, nil
}

func (r *budgetRepository) GetByUserCategoryYear(userID, categoryID uuid.UUID, year int) (*models.Budget, error) {
	var budget models.Budget
	err := r.db.
		Where("user_id = ? AND category_id = ? AND year = ?", userID, categoryID, year).
		First(&budget).Error
	if err != nil {
		return nil, err
	}
	return &budget, nil
}

func (r *budgetRepository) Update(budget *models.Budget) error {
	return r.db.Save(budget).Error
}

func (r *budgetRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Budget{}, "id = ?", id).Error
}

type catSpentRow struct {
	CategoryID uuid.UUID
	Total      float64
}

// SumSpentByCategory aggregates expense transactions for a user in a year,
// grouped by category_id. Only type='expense' transactions are counted.
func (r *budgetRepository) SumSpentByCategory(userID uuid.UUID, year int) (map[uuid.UUID]float64, error) {
	var rows []catSpentRow
	err := r.db.Raw(`
		SELECT category_id, COALESCE(SUM(amount), 0) AS total
		FROM transactions
		WHERE user_id = ?
		  AND type = 'expense'
		  AND EXTRACT(YEAR FROM date) = ?
		  AND deleted_at IS NULL
		GROUP BY category_id
	`, userID, year).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	result := make(map[uuid.UUID]float64, len(rows))
	for _, row := range rows {
		result[row.CategoryID] = row.Total
	}
	return result, nil
}
