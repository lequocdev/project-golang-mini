package services

import (
	"example/web-service-gin/internal/models"
	"example/web-service-gin/internal/repositories"
)

type EmployeeService interface {
	CreateEmployee(emp *models.Employee) error
	GetAllEmployees() ([]models.Employee, error)
	GetEmployeeByID(id uint) (*models.Employee, error)
	UpdateEmployee(emp *models.Employee) error
	DeleteEmployee(id uint) error
}

type employeeService struct {
	repo repositories.EmployeeRepository
}

func NewEmployeeService(repo repositories.EmployeeRepository) EmployeeService {
	return &employeeService{repo: repo}
}

func (s *employeeService) CreateEmployee(emp *models.Employee) error {
	return s.repo.Create(emp)
}

func (s *employeeService) GetAllEmployees() ([]models.Employee, error) {
	return s.repo.GetAll()
}

func (s *employeeService) GetEmployeeByID(id uint) (*models.Employee, error) {
	return s.repo.GetByID(id)
}

func (s *employeeService) UpdateEmployee(emp *models.Employee) error {
	return s.repo.Update(emp)
}

func (s *employeeService) DeleteEmployee(id uint) error {
	return s.repo.Delete(id)
}
