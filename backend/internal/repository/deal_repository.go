package repository

import (
	"backend/internal/domain"
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type DealRepository struct {
	db db
}

const marketDealFields = "id, customer_id, freelancer_id, order_id, title, amount, status, CASE WHEN order_id IS NULL THEN 'service' ELSE 'order' END AS source, false AS reviewed"

func (r *DealRepository) List(ctx context.Context, userID uuid.UUID) ([]domain.Deal, error) {
	return collectRows[domain.Deal](r.db.conn(ctx).Query(ctx,
		"SELECT "+marketDealFields+" FROM deals WHERE customer_id = $1 OR freelancer_id = $1 ORDER BY created_at DESC, id", userID))
}

func (r *DealRepository) Create(ctx context.Context, deal domain.Deal, serviceID *uuid.UUID) (domain.Deal, error) {
	result, err := collectOne[domain.Deal](r.db.conn(ctx).Query(ctx,
		"INSERT INTO deals (customer_id, freelancer_id, order_id, service_id, title, amount) VALUES ($1, $2, $3, $4, $5, $6) RETURNING "+marketDealFields,
		deal.CustomerID, deal.FreelancerID, deal.OrderID, serviceID, deal.Title, deal.Amount))
	switch uniqueViolation(err) {
	case "deals_order_id_key", "deals_active_service_idx":
		return result, ErrDuplicateAction
	}
	return result, err
}

func (r *DealRepository) LockByID(ctx context.Context, id uuid.UUID) (domain.Deal, error) {
	return collectOne[domain.Deal](r.db.conn(ctx).Query(ctx,
		"SELECT "+marketDealFields+" FROM deals WHERE id = $1 FOR UPDATE", id))
}

func (r *DealRepository) SetStatus(ctx context.Context, id uuid.UUID, status string) (domain.Deal, error) {
	return collectOne[domain.Deal](r.db.conn(ctx).Query(ctx,
		"UPDATE deals SET status = $2 WHERE id = $1 RETURNING "+marketDealFields, id, status))
}

func (r *DealRepository) CountReleasedForFreelancer(ctx context.Context, id uuid.UUID) (int64, error) {
	rows, err := r.db.conn(ctx).Query(ctx,
		"SELECT count(*) FROM deals WHERE freelancer_id = $1 AND status = 'released'", id)
	if err != nil {
		return 0, err
	}
	return pgx.CollectExactlyOneRow(rows, pgx.RowTo[int64])
}
