package service

import (
	"backend/internal/domain"
	"backend/internal/repository"
	"context"
	"errors"

	"github.com/google/uuid"
)

const (
	marketDealPending    = "pending"
	marketDealFunded     = "funded"
	marketDealDelivered  = "delivered"
	marketDealReleased   = "released"
	marketRoleCustomer   = "customer"
	marketRoleFreelancer = "freelancer"
)

type DealRepository interface {
	List(context.Context, uuid.UUID) ([]domain.Deal, error)
	LockByID(context.Context, uuid.UUID) (domain.Deal, error)
	SetStatus(context.Context, uuid.UUID, string) (domain.Deal, error)
}

type DealCreator interface {
	Create(context.Context, domain.Deal, *uuid.UUID) (domain.Deal, error)
}

type DealOrders interface {
	SetStatus(context.Context, uuid.UUID, string) error
}

type DealReviews interface {
	ListReviewedDealIDs(context.Context, uuid.UUID) ([]uuid.UUID, error)
}

type DealService struct {
	tx      Transactor
	deals   DealRepository
	orders  DealOrders
	reviews DealReviews
}

func (s *DealService) ListDeals(ctx context.Context, userID uuid.UUID) ([]domain.Deal, error) {
	deals, err := s.deals.List(ctx, userID)
	if err != nil || len(deals) == 0 {
		return deals, err
	}
	reviewed, err := s.reviews.ListReviewedDealIDs(ctx, userID)
	if err != nil {
		return nil, err
	}
	reviewedDeals := make(map[uuid.UUID]bool, len(reviewed))
	for _, id := range reviewed {
		reviewedDeals[id] = true
	}
	for i := range deals {
		deals[i].Reviewed = reviewedDeals[deals[i].ID]
	}
	return deals, nil
}

func (s *DealService) FundDeal(ctx context.Context, userID, dealID uuid.UUID) (domain.Deal, error) {
	return s.transitionDeal(ctx, userID, dealID, marketRoleCustomer, marketDealPending, marketDealFunded)
}

func (s *DealService) DeliverDeal(ctx context.Context, userID, dealID uuid.UUID) (domain.Deal, error) {
	return s.transitionDeal(ctx, userID, dealID, marketRoleFreelancer, marketDealFunded, marketDealDelivered)
}

func (s *DealService) ReleaseDeal(ctx context.Context, userID, dealID uuid.UUID) (domain.Deal, error) {
	return s.transitionDeal(ctx, userID, dealID, marketRoleCustomer, marketDealDelivered, marketDealReleased)
}

func (s *DealService) transitionDeal(ctx context.Context, userID, dealID uuid.UUID, actor, from, to string) (domain.Deal, error) {
	var result domain.Deal
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		deal, err := s.deals.LockByID(ctx, dealID)
		if errors.Is(err, repository.ErrNotFound) {
			return errResourceNotFound
		}
		if err != nil {
			return err
		}
		allowedID := deal.CustomerID
		if actor == marketRoleFreelancer {
			allowedID = deal.FreelancerID
		}
		if allowedID != userID {
			return errActionForbidden
		}
		if deal.Status != from {
			return errStateConflict
		}
		result, err = s.deals.SetStatus(ctx, deal.ID, to)
		if err != nil {
			return err
		}
		if to == marketDealReleased && deal.OrderID != nil {
			return s.orders.SetStatus(ctx, *deal.OrderID, marketOrderCompleted)
		}
		return nil
	})
	return result, err
}
