package services

import (
	"errors"
	"example/web-service-gin/internal/repositories"
	"example/web-service-gin/internal/utils"
	"example/web-service-gin/internal/dto"	
)

type AuthService struct {
	userRepo repositories.UserRepository
}

func NewAuthService(userRepo repositories.UserRepository) *AuthService {
	return &AuthService{userRepo: userRepo}
}

func (s *AuthService) Login(req dto.LoginRequest) (*dto.LoginResponse, error) {
	user, err := s.userRepo.GetByEmail(req.Email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	// Compare req.Password (plain) with user.Password (hash)
	err = utils.ComparePassword(req.Password, user.Password)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	token, err := utils.GenerateToken(user)
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		Token: token,
	}, nil
}