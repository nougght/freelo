package service

import (
	"backend/internal/domain"
	"backend/internal/repository"
	"context"
	"errors"
	"math"
	"strings"

	"github.com/google/uuid"
)

type ReviewRepository interface {
	ListReceived(context.Context, uuid.UUID) ([]domain.Review, error)
	Create(context.Context, domain.Review, string) error
}

type ReviewDeals interface {
	LockByID(context.Context, uuid.UUID) (domain.Deal, error)
}

type ReviewUsers interface {
	GetUserByID(context.Context, uuid.UUID) (domain.User, error)
}

type ReviewService struct {
	tx      Transactor
	deals   ReviewDeals
	reviews ReviewRepository
	users   ReviewUsers
}

func (s *ReviewService) ReviewDeal(ctx context.Context, review domain.Review) (domain.Deal, error) {
	review.Comment = strings.TrimSpace(review.Comment)
	if review.Comment == "" {
		return domain.Deal{}, invalidInput("review comment must not be blank")
	}
	var result domain.Deal
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		deal, err := s.deals.LockByID(ctx, review.DealID)
		if errors.Is(err, repository.ErrNotFound) {
			return errResourceNotFound
		}
		if err != nil {
			return err
		}
		var role string
		switch review.ReviewerID {
		case deal.CustomerID:
			review.RecipientID = deal.FreelancerID
			role = marketRoleFreelancer
		case deal.FreelancerID:
			review.RecipientID = deal.CustomerID
			role = marketRoleCustomer
		default:
			return errActionForbidden
		}
		if deal.Status != marketDealReleased {
			return errStateConflict
		}
		if err := s.reviews.Create(ctx, review, role); err != nil {
			if errors.Is(err, repository.ErrDuplicateAction) {
				return errStateConflict
			}
			return err
		}
		result = deal
		result.Reviewed = true
		return nil
	})
	return result, err
}

func (s *ReviewService) GetRating(ctx context.Context, userID uuid.UUID) (domain.Rating, error) {
	if _, err := s.users.GetUserByID(ctx, userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return domain.Rating{}, ErrUserNotFound
		}
		return domain.Rating{}, err
	}
	reviews, err := s.reviews.ListReceived(ctx, userID)
	if err != nil {
		return domain.Rating{}, err
	}
	var sum int64
	for _, review := range reviews {
		sum += int64(review.Rating)
	}
	rating := domain.Rating{Count: len(reviews), Reviews: reviews}
	if rating.Count > 0 {
		rating.Average = math.Round(float64(sum)/float64(rating.Count)*100) / 100
	}
	return rating, nil
}

func combineRating(average float64, count int64, market repository.RatingSummary) (float64, int64) {
	if market.Count == 0 {
		return average, count
	}
	total := average*float64(count) + float64(market.Total)
	count += market.Count
	return math.Round(total/float64(count)*100) / 100, count
}
