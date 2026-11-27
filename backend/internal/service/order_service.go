package service

import (
	"backend/internal/domain"
	"context"
)

const (
	marketOrderOpen      = "open"
	marketOrderAssigned  = "assigned"
	marketOrderCompleted = "completed"
)

type OrderService struct {
	orders ListingRepository
}

func (s *OrderService) ListOrders(ctx context.Context) ([]domain.Listing, error) {
	return s.orders.List(ctx)
}

func (s *OrderService) CreateOrder(ctx context.Context, listing domain.Listing) (domain.Listing, error) {
	return createListing(ctx, s.orders, listing)
}
