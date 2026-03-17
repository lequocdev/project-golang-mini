package models

import (
	"time"

	"gorm.io/gorm"
)

type Position struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Title     string         `gorm:"size:100;not null" json:"title"`
	Level     string         `gorm:"size:50" json:"level"` // e.g., Junior, Senior, Manager
	BaseSalary float64       `json:"base_salary"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
