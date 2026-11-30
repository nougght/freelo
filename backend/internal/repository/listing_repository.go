package repository

import (
	"backend/internal/domain"
	"context"

	"github.com/google/uuid"
)

type ListingRepository struct {
	db    db
	table string
}

const marketListingFields = "id, owner_id, title, description, amount, status"

func (r *ListingRepository) List(ctx context.Context) ([]domain.Listing, error) {
	return collectRows[domain.Listing](r.db.conn(ctx).Query(ctx,
		"SELECT "+marketListingFields+" FROM "+r.table+" ORDER BY created_at DESC, id"))
}

func (r *ListingRepository) Create(ctx context.Context, listing domain.Listing) (domain.Listing, error) {
	return collectOne[domain.Listing](r.db.conn(ctx).Query(ctx,
		"INSERT INTO "+r.table+" (owner_id, title, description, amount) VALUES ($1, $2, $3, $4) RETURNING "+marketListingFields,
		listing.OwnerID, listing.Title, listing.Description, listing.Amount))
}

func (r *ListingRepository) GetByID(ctx context.Context, id uuid.UUID) (domain.Listing, error) {
	return r.getByID(ctx, id, "")
}

func (r *ListingRepository) LockByID(ctx context.Context, id uuid.UUID) (domain.Listing, error) {
	return r.getByID(ctx, id, " FOR UPDATE")
}

func (r *ListingRepository) getByID(ctx context.Context, id uuid.UUID, lockingClause string) (domain.Listing, error) {
	return collectOne[domain.Listing](r.db.conn(ctx).Query(ctx,
		"SELECT "+marketListingFields+" FROM "+r.table+" WHERE id = $1"+lockingClause, id))
}

func (r *ListingRepository) SetStatus(ctx context.Context, id uuid.UUID, status string) error {
	_, err := r.db.conn(ctx).Exec(ctx, "UPDATE "+r.table+" SET status = $2 WHERE id = $1", id, status)
	return err
}
