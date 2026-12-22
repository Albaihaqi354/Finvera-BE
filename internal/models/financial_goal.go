package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// FinancialGoal represents a user's financial target (dana darurat, liburan, rumah, etc.)
// Progress is tracked via CurrentAmount, which the user updates manually.
type FinancialGoal struct {
	ID            uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID        uuid.UUID      `gorm:"type:uuid;not null;index" json:"userId"`
	User          User           `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Name          string         `gorm:"type:varchar(150);not null" json:"name"`
	Description   string         `gorm:"type:varchar(500)" json:"description"`
	Category      string         `gorm:"type:varchar(50);not null;default:'other'" json:"category"` // emergency_fund|vacation|wedding|vehicle|house|education|retirement|business|other
	TargetAmount  float64        `gorm:"type:decimal(18,2);not null" json:"targetAmount"`
	CurrentAmount float64        `gorm:"type:decimal(18,2);not null;default:0" json:"currentAmount"`
	Currency      string         `gorm:"type:varchar(10);not null;default:'IDR'" json:"currency"`
	TargetDate    *time.Time     `gorm:"type:date" json:"targetDate"`
	Priority      int            `gorm:"type:int;not null;default:2" json:"priority"` // 1=high 2=medium 3=low
	Status        string         `gorm:"type:varchar(20);not null;default:'active'" json:"status"` // active|completed|cancelled
	Note          string         `gorm:"type:varchar(500)" json:"note"`
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}
