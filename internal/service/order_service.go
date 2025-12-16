package service

import (
	"context"
	"GoLedger/internal/models"
	"GoLedger/internal/repository"
)

type orderService struct {
	orderRepo repository.OrderRepository
}

// NewOrderService creates a new OrderService
func NewOrderService(orderRepo repository.OrderRepository) OrderService {
	return &orderService{
		orderRepo: orderRepo,
	}
}

func (s *orderService) Create(order *models.Order) error {
	return s.orderRepo.Create(context.Background(), order)
}

func (s *orderService) GetByID(id int64) (*models.Order, error) {
	return s.orderRepo.FindByID(context.Background(), id)
}

func (s *orderService) GetByUserID(userID int64, limit, offset int) ([]*models.Order, error) {
	return s.orderRepo.FindByUserID(context.Background(), userID, limit, offset)
}

func (s *orderService) Update(order *models.Order) error {
	return s.orderRepo.Update(context.Background(), order)
}

func (s *orderService) UpdateStatus(id int64, status string) error {
	return s.orderRepo.UpdateStatus(context.Background(), id, status)
}

func (s *orderService) Delete(id int64) error {
	return s.orderRepo.Delete(context.Background(), id)
}