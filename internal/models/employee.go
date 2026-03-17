package models

import (
	"time"

	"gorm.io/gorm"
)

type Employee struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	FirstName    string         `gorm:"size:100;not null" json:"first_name"`
	LastName     string         `gorm:"size:100;not null" json:"last_name"`
	Email        string         `gorm:"size:100;unique;not null" json:"email"`
	Phone        string         `gorm:"size:20" json:"phone"`
	Address      string         `gorm:"type:text" json:"address"`
	BirthDate    *time.Time     `json:"birth_date"`
	HireDate     time.Time      `json:"hire_date"`
	DepartmentID uint           `json:"department_id"`
	Department   Department     `gorm:"foreignKey:DepartmentID" json:"department"`
	PositionID   uint           `json:"position_id"`
	Position     Position       `gorm:"foreignKey:PositionID" json:"position"`
	Status       string         `gorm:"size:20;default:'active'" json:"status"` // active, inactive, probation
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}
