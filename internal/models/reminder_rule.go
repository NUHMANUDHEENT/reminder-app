package models

import (
	"time"

	"gorm.io/gorm"
)

type ReminderRule struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	Name           string         `json:"name"`
	Description    string         `json:"description"`
	ConditionType  string         `json:"condition_type"` // before_due, overdue, on_due
	ConditionValue int            `json:"condition_value"`
	IsActive       bool           `json:"is_active"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`	
}
