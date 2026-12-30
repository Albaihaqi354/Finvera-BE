package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Template stores a reusable transaction preset per user.
// It mirrors Transaction fields but nothing is booked until the user
// explicitly fires "Use Template" which creates a real Transaction.
type Template struct {
	ID              uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID          uuid.UUID      `gorm:"type:uuid;not null;index" json:"userId"`
	User            User           `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	TemplateName    string         `gorm:"type:varchar(150);not null" json:"templateName"`
	Type            string         `gorm:"type:varchar(50);not null" json:"type"` // income|expense|transfer
	Amount          *float64       `gorm:"type:decimal(18,2)"       json:"amount"` // nullable — optional default
	AccountID       uuid.UUID      `gorm:"type:uuid;not null;index" json:"accountId"`
	Account         Account        `gorm:"foreignKey:AccountID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"-"`
	TargetAccountID *uuid.UUID     `gorm:"type:uuid;index"          json:"targetAccountId"`
	TargetAccount   *Account       `gorm:"foreignKey:TargetAccountID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"-"`
	CategoryID      uuid.UUID      `gorm:"type:uuid;not null;index" json:"categoryId"`
	Category        Category       `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"-"`
	Note            string         `gorm:"type:varchar(500)"        json:"note"`
	Tags            []Tag          `gorm:"many2many:template_tags;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"tags"`
	CreatedAt       time.Time      `json:"createdAt"`
	UpdatedAt       time.Time      `json:"updatedAt"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}
