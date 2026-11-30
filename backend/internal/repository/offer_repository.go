package repository

import (
	"backend/internal/domain"
	"context"

	"github.com/google/uuid"
)

type OfferRepository struct {
	db db
}

const marketOfferFields = "id, order_id, freelancer_id, message, amount, status"

func (r *OfferRepository) List(ctx context.Context, orderID uuid.UUID, freelancerID *uuid.UUID) ([]domain.Offer, error) {
	return collectRows[domain.Offer](r.db.conn(ctx).Query(ctx,
		"SELECT "+marketOfferFields+" FROM offers WHERE order_id = $1 AND ($2::uuid IS NULL OR freelancer_id = $2) ORDER BY created_at, id",
		orderID, freelancerID))
}

func (r *OfferRepository) Create(ctx context.Context, offer domain.Offer) (domain.Offer, error) {
	result, err := collectOne[domain.Offer](r.db.conn(ctx).Query(ctx,
		"INSERT INTO offers (order_id, freelancer_id, message, amount) VALUES ($1, $2, $3, $4) RETURNING "+marketOfferFields,
		offer.OrderID, offer.FreelancerID, offer.Message, offer.Amount))
	if uniqueViolation(err) == "offers_order_id_freelancer_id_key" {
		return result, ErrDuplicateAction
	}
	return result, err
}

func (r *OfferRepository) GetByID(ctx context.Context, id uuid.UUID) (domain.Offer, error) {
	return collectOne[domain.Offer](r.db.conn(ctx).Query(ctx,
		"SELECT "+marketOfferFields+" FROM offers WHERE id = $1", id))
}

func (r *OfferRepository) Resolve(ctx context.Context, orderID, acceptedID uuid.UUID) error {
	_, err := r.db.conn(ctx).Exec(ctx, `
		UPDATE offers
		SET status = CASE WHEN id = $2 THEN 'accepted' ELSE 'rejected' END
		WHERE order_id = $1 AND status = 'pending'`, orderID, acceptedID)
	return err
}
