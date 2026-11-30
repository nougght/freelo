package service

import (
	"backend/internal/domain"
	"context"
	"strings"
)

type ListingRepository interface {
	List(context.Context) ([]domain.Listing, error)
	Create(context.Context, domain.Listing) (domain.Listing, error)
}

func createListing(ctx context.Context, repo ListingRepository, listing domain.Listing) (domain.Listing, error) {
	listing.Title = strings.TrimSpace(listing.Title)
	listing.Description = strings.TrimSpace(listing.Description)
	if listing.Title == "" || listing.Description == "" {
		return domain.Listing{}, invalidInput("title and description must not be blank")
	}
	return repo.Create(ctx, listing)
}
