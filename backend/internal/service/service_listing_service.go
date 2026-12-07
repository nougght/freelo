package service

import (
	"backend/internal/domain"
	"backend/internal/repository"
	"context"
	"errors"

	"github.com/google/uuid"
)

type ServiceListingRepository interface {
	ListingRepository
	GetByID(context.Context, uuid.UUID) (domain.Listing, error)
}

type ServiceListingService struct {
	tx            Transactor
	notifications NotificationWriter
	listings      ServiceListingRepository
	deals         DealCreator
}

func (s *ServiceListingService) ListServices(ctx context.Context) ([]domain.Listing, error) {
	return s.listings.List(ctx)
}

func (s *ServiceListingService) CreateService(ctx context.Context, listing domain.Listing) (domain.Listing, error) {
	return createListing(ctx, s.listings, listing)
}

func (s *ServiceListingService) BuyService(ctx context.Context, customerID, serviceID uuid.UUID) (domain.Deal, error) {
	listing, err := s.listings.GetByID(ctx, serviceID)
	if errors.Is(err, repository.ErrNotFound) {
		return domain.Deal{}, errResourceNotFound
	}
	if err != nil {
		return domain.Deal{}, err
	}
	if listing.OwnerID == customerID {
		return domain.Deal{}, errActionForbidden
	}
	var result domain.Deal
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		var err error
		result, err = s.deals.Create(ctx, domain.Deal{
			CustomerID:   customerID,
			FreelancerID: listing.OwnerID,
			Title:        listing.Title,
			Amount:       listing.Amount,
		}, &listing.ID)
		if errors.Is(err, repository.ErrDuplicateAction) {
			return errStateConflict
		}
		if err != nil {
			return err
		}
		return s.notifications.Create(ctx, listing.OwnerID, domain.Notification{ActorID: customerID, Kind: "service_purchased", Subject: listing.Title, TargetID: result.ID})
	})
	return result, err
}
