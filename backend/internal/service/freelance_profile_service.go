package service

import (
	"backend/internal/domain"
	"backend/internal/repository"
	"context"
	"errors"

	"github.com/google/uuid"
)

type FreelanceProfileRepository interface {
	GetFreelanceProfileByUserID(ctx context.Context, userID uuid.UUID) (domain.FreelanceProfile, error)
	UpsertFreelanceProfile(ctx context.Context, userID uuid.UUID, params repository.UpsertFreelanceProfileParams) (domain.FreelanceProfile, error)
	DeleteFreelanceProfile(ctx context.Context, userID uuid.UUID) error
}

type FreelanceProfileService struct {
	profiles FreelanceProfileRepository
	ratings  ProfileRatings
	deals    CompletedDeals
}

type ProfileRatings interface {
	RatingByRole(context.Context, uuid.UUID, string) (repository.RatingSummary, error)
}

type CompletedDeals interface {
	CountReleasedForFreelancer(context.Context, uuid.UUID) (int64, error)
}

func NewFreelanceProfileService(profiles FreelanceProfileRepository, ratings ProfileRatings, deals CompletedDeals) *FreelanceProfileService {
	return &FreelanceProfileService{profiles: profiles, ratings: ratings, deals: deals}
}

func (s *FreelanceProfileService) GetFreelanceProfile(ctx context.Context, userID uuid.UUID) (domain.FreelanceProfile, error) {
	profile, err := s.profiles.GetFreelanceProfileByUserID(ctx, userID)
	if errors.Is(err, repository.ErrNotFound) {
		return domain.FreelanceProfile{}, ErrFreelanceProfileNotFound
	}
	if err != nil {
		return domain.FreelanceProfile{}, err
	}
	return s.withDealStats(ctx, profile)
}

type UpsertFreelanceProfileInput struct {
	BioShort *string
	Bio      *string
}

func (s *FreelanceProfileService) UpsertFreelanceProfile(ctx context.Context, userID uuid.UUID, in UpsertFreelanceProfileInput) (domain.FreelanceProfile, error) {
	profile, err := s.profiles.UpsertFreelanceProfile(ctx, userID, repository.UpsertFreelanceProfileParams{
		BioShort: in.BioShort,
		Bio:      in.Bio,
	})
	if err != nil {
		return domain.FreelanceProfile{}, err
	}
	return s.withDealStats(ctx, profile)
}

func (s *FreelanceProfileService) withDealStats(ctx context.Context, profile domain.FreelanceProfile) (domain.FreelanceProfile, error) {
	rating, err := s.ratings.RatingByRole(ctx, profile.UserID, marketRoleFreelancer)
	if err != nil {
		return domain.FreelanceProfile{}, err
	}
	completed, err := s.deals.CountReleasedForFreelancer(ctx, profile.UserID)
	if err != nil {
		return domain.FreelanceProfile{}, err
	}
	profile.RatingAvg, profile.RatingCount = combineRating(profile.RatingAvg, profile.RatingCount, rating)
	profile.OrdersCompleted += completed
	return profile, nil
}

func (s *FreelanceProfileService) DeleteFreelanceProfile(ctx context.Context, userID uuid.UUID) error {
	err := s.profiles.DeleteFreelanceProfile(ctx, userID)
	if errors.Is(err, repository.ErrNotFound) {
		return ErrFreelanceProfileNotFound
	}
	return err
}
