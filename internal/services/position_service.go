package services

import (
	"example/web-service-gin/internal/models"
	"example/web-service-gin/internal/repositories"
)

type PositionService interface {
	CreatePosition(position *models.Position) error
	GetAllPositions() ([]models.Position, error)
	GetPositionByID(id uint) (*models.Position, error)
	UpdatePosition(position *models.Position) error
	DeletePosition(id uint) error
}

type positionService struct {
	repo repositories.PositionRepository
}

func NewPositionService(repo repositories.PositionRepository) PositionService {
	return &positionService{repo: repo}
}

func (s *positionService) CreatePosition(position *models.Position) error {
	return s.repo.Create(position)
}

func (s *positionService) GetAllPositions() ([]models.Position, error) {
	return s.repo.GetAll()
}

func (s *positionService) GetPositionByID(id uint) (*models.Position, error) {
	return s.repo.GetByID(id)
}

func (s *positionService) UpdatePosition(position *models.Position) error {
	return s.repo.Update(position)
}

func (s *positionService) DeletePosition(id uint) error {
	return s.repo.Delete(id)
}