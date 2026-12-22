package repository

import (
	"finvera-be/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GoalRepository interface {
	Create(goal *models.FinancialGoal) error
	GetByUserID(userID uuid.UUID, page, limit int, status string) ([]models.FinancialGoal, int64, error)
	GetByID(id uuid.UUID) (*models.FinancialGoal, error)
	Update(goal *models.FinancialGoal) error
	Delete(id uuid.UUID) error
}

type goalRepository struct {
	db *gorm.DB
}

func NewGoalRepository(db *gorm.DB) GoalRepository {
	return &goalRepository{db: db}
}

func (r *goalRepository) Create(goal *models.FinancialGoal) error {
	return r.db.Create(goal).Error
}

func (r *goalRepository) GetByUserID(userID uuid.UUID, page, limit int, status string) ([]models.FinancialGoal, int64, error) {
	var goals []models.FinancialGoal
	var total int64

	q := r.db.Where("user_id = ?", userID)
	if status != "" {
		q = q.Where("status = ?", status)
	}

	if err := q.Model(&models.FinancialGoal{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := q.Order("priority asc, created_at desc").
		Offset(offset).Limit(limit).
		Find(&goals).Error
	return goals, total, err
}

func (r *goalRepository) GetByID(id uuid.UUID) (*models.FinancialGoal, error) {
	var goal models.FinancialGoal
	err := r.db.First(&goal, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &goal, nil
}

func (r *goalRepository) Update(goal *models.FinancialGoal) error {
	return r.db.Save(goal).Error
}

func (r *goalRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.FinancialGoal{}, "id = ?", id).Error
}
