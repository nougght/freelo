package repository

import (
	"backend/internal/domain"
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type ReviewRepository struct {
	db db
}

const marketReviewFields = "id, deal_id, reviewer_id, recipient_id, rating, comment"

func (r *ReviewRepository) ListReceived(ctx context.Context, recipientID uuid.UUID) ([]domain.Review, error) {
	return collectRows[domain.Review](r.db.conn(ctx).Query(ctx,
		"SELECT "+marketReviewFields+" FROM reviews WHERE recipient_id = $1 ORDER BY created_at DESC, id", recipientID))
}

func (r *ReviewRepository) ListReviewedDealIDs(ctx context.Context, reviewerID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.db.conn(ctx).Query(ctx, "SELECT deal_id FROM reviews WHERE reviewer_id = $1", reviewerID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
}

func (r *ReviewRepository) Create(ctx context.Context, review domain.Review, recipientRole string) error {
	_, err := r.db.conn(ctx).Exec(ctx, `
		INSERT INTO reviews (deal_id, reviewer_id, recipient_id, recipient_role, rating, comment)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		review.DealID, review.ReviewerID, review.RecipientID, recipientRole, review.Rating, review.Comment)
	if uniqueViolation(err) == "reviews_deal_id_reviewer_id_key" {
		return ErrDuplicateAction
	}
	return err
}

type RatingSummary struct {
	Total int64
	Count int64
}

func (r *ReviewRepository) RatingByRole(ctx context.Context, recipientID uuid.UUID, role string) (RatingSummary, error) {
	return collectOne[RatingSummary](r.db.conn(ctx).Query(ctx, `
		SELECT COALESCE(sum(rating), 0) AS total, count(*) AS count
		FROM reviews WHERE recipient_id = $1 AND recipient_role = $2`, recipientID, role))
}
