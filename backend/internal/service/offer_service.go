package service

import (
	"backend/internal/domain"
	"backend/internal/repository"
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
)

type OfferRepository interface {
	List(context.Context, uuid.UUID, *uuid.UUID) ([]domain.Offer, error)
	Create(context.Context, domain.Offer) (domain.Offer, error)
	GetByID(context.Context, uuid.UUID) (domain.Offer, error)
	Resolve(context.Context, uuid.UUID, uuid.UUID) error
}

type OfferOrders interface {
	GetByID(context.Context, uuid.UUID) (domain.Listing, error)
	LockByID(context.Context, uuid.UUID) (domain.Listing, error)
	SetStatus(context.Context, uuid.UUID, string) error
}

type OfferService struct {
	notifications NotificationWriter
	tx            Transactor
	orders        OfferOrders
	offers        OfferRepository
	deals         DealCreator
}

func (s *OfferService) ListOffers(ctx context.Context, userID, orderID uuid.UUID) ([]domain.Offer, error) {
	order, err := s.orders.GetByID(ctx, orderID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, errResourceNotFound
	}
	if err != nil {
		return nil, err
	}
	if order.OwnerID == userID {
		return s.offers.List(ctx, orderID, nil)
	}
	return s.offers.List(ctx, orderID, &userID)
}

func (s *OfferService) CreateOffer(ctx context.Context, offer domain.Offer) (domain.Offer, error) {
	offer.Message = strings.TrimSpace(offer.Message)
	if offer.Message == "" {
		return domain.Offer{}, invalidInput("offer message must not be blank")
	}
	var result domain.Offer
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		order, err := s.orders.LockByID(ctx, offer.OrderID)
		if errors.Is(err, repository.ErrNotFound) {
			return errResourceNotFound
		}
		if err != nil {
			return err
		}
		if order.OwnerID == offer.FreelancerID {
			return errActionForbidden
		}
		if order.Status != marketOrderOpen {
			return errStateConflict
		}
		result, err = s.offers.Create(ctx, offer)
		if errors.Is(err, repository.ErrDuplicateAction) {
			return errStateConflict
		}
		if err != nil {
			return err
		}
		return s.notifications.Create(ctx, order.OwnerID, domain.Notification{ActorID: offer.FreelancerID, Kind: "new_offer", Subject: order.Title, TargetID: order.ID})
	})
	return result, err
}

func (s *OfferService) AcceptOffer(ctx context.Context, customerID, offerID uuid.UUID) (domain.Deal, error) {
	var result domain.Deal
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		offer, err := s.offers.GetByID(ctx, offerID)
		if errors.Is(err, repository.ErrNotFound) {
			return errResourceNotFound
		}
		if err != nil {
			return err
		}
		order, err := s.orders.LockByID(ctx, offer.OrderID)
		if err != nil {
			return err
		}
		if order.OwnerID != customerID {
			return errActionForbidden
		}
		if order.Status != marketOrderOpen || offer.Status != "pending" {
			return errStateConflict
		}
		result, err = s.deals.Create(ctx, domain.Deal{
			CustomerID:   customerID,
			FreelancerID: offer.FreelancerID,
			OrderID:      &order.ID,
			Title:        order.Title,
			Amount:       offer.Amount,
		}, nil)
		if errors.Is(err, repository.ErrDuplicateAction) {
			return errStateConflict
		}
		if err != nil {
			return err
		}
		if err := s.offers.Resolve(ctx, order.ID, offer.ID); err != nil {
			return err
		}
		if err := s.orders.SetStatus(ctx, order.ID, marketOrderAssigned); err != nil {
			return err
		}
		return s.notifications.Create(ctx, offer.FreelancerID, domain.Notification{ActorID: customerID, Kind: "offer_accepted", Subject: order.Title, TargetID: result.ID})
	})
	return result, err
}
