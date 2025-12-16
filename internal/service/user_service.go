package service

import (
	"context"
	"GoLedger/internal/models"
	"GoLedger/internal/repository"
)

type userService struct {
	userRepo repository.UserRepository
}

// NewUserService creates a new UserService
func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{
		userRepo: userRepo,
	}
}

func (s *userService) Create(user *models.User) error {
	return s.userRepo.Create(context.Background(), user)
}

func (s *userService) GetByID(id int64) (*models.User, error) {
	return s.userRepo.FindByID(context.Background(), id)
}

func (s *userService) GetByEmail(email string) (*models.User, error) {
	return s.userRepo.FindByEmail(context.Background(), email)
}

func (s *userService) GetAll(limit, offset int) ([]*models.User, error) {
	return s.userRepo.FindAll(context.Background(), limit, offset)
}

func (s *userService) GetWithOrders(userID int64) (*models.User, error) {
	return s.userRepo.FindWithOrders(context.Background(), userID)
}

func (s *userService) Update(user *models.User) error {
	return s.userRepo.Update(context.Background(), user)
}

func (s *userService) Delete(id int64) error {
	return s.userRepo.Delete(context.Background(), id)
}