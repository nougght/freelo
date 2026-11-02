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
}

func NewFreelanceProfileService(profiles FreelanceProfileRepository) *FreelanceProfileService {
	return &FreelanceProfileService{profiles: profiles}
}

func (s *FreelanceProfileService) GetFreelanceProfile(ctx context.Context, userID uuid.UUID) (domain.FreelanceProfile, error) {
	profile, err := s.profiles.GetFreelanceProfileByUserID(ctx, userID)
	if errors.Is(err, repository.ErrNotFound) {
		return domain.FreelanceProfile{}, ErrFreelanceProfileNotFound
	}
	return profile, err
}

type UpsertFreelanceProfileInput struct {
	BioShort *string
	Bio      *string
}

func (s *FreelanceProfileService) UpsertFreelanceProfile(ctx context.Context, userID uuid.UUID, in UpsertFreelanceProfileInput) (domain.FreelanceProfile, error) {
	return s.profiles.UpsertFreelanceProfile(ctx, userID, repository.UpsertFreelanceProfileParams{
		BioShort: in.BioShort,
		Bio:      in.Bio,
	})
}

func (s *FreelanceProfileService) DeleteFreelanceProfile(ctx context.Context, userID uuid.UUID) error {
	err := s.profiles.DeleteFreelanceProfile(ctx, userID)
	if errors.Is(err, repository.ErrNotFound) {
		return ErrFreelanceProfileNotFound
	}
	return err
}
