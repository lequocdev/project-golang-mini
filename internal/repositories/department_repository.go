package repositories

import (
	"example/web-service-gin/internal/models"

	"gorm.io/gorm"
)

type DepartmentRepository interface {
	Create(dept *models.Department) error
	GetAll() ([]models.Department, error)
	GetByID(id uint) (*models.Department, error)
	Update(dept *models.Department) error
	Delete(id uint) error
}

type departmentRepository struct {
	db *gorm.DB
}

func NewDepartmentRepository(db *gorm.DB) DepartmentRepository {
	return &departmentRepository{db: db}
}

func (r *departmentRepository) Create(dept *models.Department) error {
	return r.db.Create(dept).Error
}

func (r *departmentRepository) GetAll() ([]models.Department, error) {
	var depts []models.Department
	err := r.db.Find(&depts).Error
	return depts, err
}

func (r *departmentRepository) GetByID(id uint) (*models.Department, error) {
	var dept models.Department
	if err := r.db.First(&dept, id).Error; err != nil {
		return nil, err
	}
	return &dept, nil
}

func (r *departmentRepository) Update(dept *models.Department) error {
	return r.db.Save(dept).Error
}

func (r *departmentRepository) Delete(id uint) error {
	return r.db.Delete(&models.Department{}, id).Error
}
