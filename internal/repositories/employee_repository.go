package repositories

import (
	"example/web-service-gin/internal/models"

	"gorm.io/gorm"
)

type EmployeeRepository interface {
	Create(emp *models.Employee) error
	GetAll() ([]models.Employee, error)
	GetByID(id uint) (*models.Employee, error)
	Update(emp *models.Employee) error
	Delete(id uint) error
}

type employeeRepository struct {
	db *gorm.DB
}

func NewEmployeeRepository(db *gorm.DB) EmployeeRepository {
	return &employeeRepository{db: db}
}

func (r *employeeRepository) Create(emp *models.Employee) error {
	return r.db.Create(emp).Error
}

func (r *employeeRepository) GetAll() ([]models.Employee, error) {
	var emps []models.Employee
	// Preload Department and Position to get full details
	err := r.db.Preload("Department").Preload("Position").Find(&emps).Error
	return emps, err
}

func (r *employeeRepository) GetByID(id uint) (*models.Employee, error) {
	var emp models.Employee
	if err := r.db.Preload("Department").Preload("Position").First(&emp, id).Error; err != nil {
		return nil, err
	}
	return &emp, nil
}

func (r *employeeRepository) Update(emp *models.Employee) error {
	return r.db.Save(emp).Error
}

func (r *employeeRepository) Delete(id uint) error {
	return r.db.Delete(&models.Employee{}, id).Error
}
