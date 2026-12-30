package repository

import (
	"finvera-be/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TemplateRepository interface {
	Create(t *models.Template) error
	GetByUserID(userID uuid.UUID, page, limit int) ([]models.Template, int64, error)
	GetByID(id uuid.UUID) (*models.Template, error)
	Update(t *models.Template) error
	Delete(id uuid.UUID) error
}

type templateRepository struct {
	db *gorm.DB
}

func NewTemplateRepository(db *gorm.DB) TemplateRepository {
	return &templateRepository{db: db}
}

func (r *templateRepository) Create(t *models.Template) error {
	return r.db.Create(t).Error
}

func (r *templateRepository) GetByUserID(userID uuid.UUID, page, limit int) ([]models.Template, int64, error) {
	var templates []models.Template
	var total int64

	q := r.db.Where("user_id = ?", userID)
	if err := q.Model(&models.Template{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := q.
		Preload("Account").
		Preload("TargetAccount").
		Preload("Category").
		Preload("Tags").
		Order("created_at desc").
		Offset(offset).Limit(limit).
		Find(&templates).Error
	return templates, total, err
}

func (r *templateRepository) GetByID(id uuid.UUID) (*models.Template, error) {
	var t models.Template
	err := r.db.
		Preload("Account").
		Preload("TargetAccount").
		Preload("Category").
		Preload("Tags").
		First(&t, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *templateRepository) Update(t *models.Template) error {
	return r.db.Save(t).Error
}

func (r *templateRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Template{}, "id = ?", id).Error
}
