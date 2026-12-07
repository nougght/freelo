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
	marketDealRefunded   = "refunded"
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

type DealEscrow interface {
	Hold(context.Context, domain.Deal) error
	Settle(context.Context, domain.Deal, bool) error
}

type DealService struct {
	escrow        DealEscrow
	notifications NotificationWriter
	tx            Transactor
	deals         DealRepository
	orders        DealOrders
	reviews       DealReviews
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

func (s *DealService) RefundDeal(ctx context.Context, userID, dealID uuid.UUID) (domain.Deal, error) {
	return s.transitionDeal(ctx, userID, dealID, marketRoleFreelancer, marketDealFunded, marketDealRefunded)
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
		notice, err := s.applyEscrow(ctx, deal, to)
		if err != nil {
			return err
		}
		result, err = s.deals.SetStatus(ctx, deal.ID, to)
		if err != nil {
			return err
		}
		if deal.OrderID != nil {
			switch to {
			case marketDealReleased:
				err = s.orders.SetStatus(ctx, *deal.OrderID, marketOrderCompleted)
			case marketDealRefunded:
				err = s.orders.SetStatus(ctx, *deal.OrderID, "cancelled")
			}
			if err != nil {
				return err
			}
		}
		recipient := deal.FreelancerID
		if actor == marketRoleFreelancer {
			recipient = deal.CustomerID
		}
		return s.notifications.Create(ctx, recipient, domain.Notification{ActorID: userID, Kind: notice, Subject: deal.Title, TargetID: deal.ID})
	})
	return result, err
}

func (s *DealService) applyEscrow(ctx context.Context, deal domain.Deal, status string) (string, error) {
	switch status {
	case marketDealFunded:
		err := s.escrow.Hold(ctx, deal)
		if errors.Is(err, repository.ErrInsufficientBalance) {
			return "", errInsufficientBalance
		}
		return "deal_funded", err
	case marketDealDelivered:
		return "deal_delivered", nil
	case marketDealReleased:
		return "deal_released", s.escrow.Settle(ctx, deal, false)
	case marketDealRefunded:
		return "deal_refunded", s.escrow.Settle(ctx, deal, true)
	default:
		return "", errStateConflict
	}
}
