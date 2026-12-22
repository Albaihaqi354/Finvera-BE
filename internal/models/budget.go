package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Budget represents a yearly spending allocation for a category.
// Realisasi (actual spending) is computed on-the-fly from transactions.
type Budget struct {
	ID         uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID     uuid.UUID      `gorm:"type:uuid;not null;index:idx_budget_user_cat_year,composite:user" json:"userId"`
	User       User           `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	CategoryID uuid.UUID      `gorm:"type:uuid;not null;index:idx_budget_user_cat_year,composite:cat" json:"categoryId"`
	Category   Category       `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Amount     float64        `gorm:"type:decimal(18,2);not null" json:"amount"`
	Currency   string         `gorm:"type:varchar(10);not null;default:'IDR'" json:"currency"`
	Year       int            `gorm:"type:int;not null;index:idx_budget_user_cat_year,composite:year" json:"year"`
	Note       string         `gorm:"type:varchar(500)" json:"note"`
	CreatedAt  time.Time      `json:"createdAt"`
	UpdatedAt  time.Time      `json:"updatedAt"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}
