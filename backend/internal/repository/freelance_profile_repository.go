package repository

import (
	"backend/internal/domain"
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

var freelanceProfileColumns = []string{
	"user_id", "bio_short", "bio", "rating_avg", "rating_count", "orders_completed", "created_at", "updated_at",
}

type FreelanceProfileRepository struct {
	db db
}

func NewFreelanceProfileRepository(db db) *FreelanceProfileRepository {
	return &FreelanceProfileRepository{db: db}
}

func (r *FreelanceProfileRepository) GetFreelanceProfileByUserID(ctx context.Context, userID uuid.UUID) (domain.FreelanceProfile, error) {
	profile, err := collectOne[domain.FreelanceProfile](r.db.conn(ctx).Query(ctx,
		`SELECT `+strings.Join(freelanceProfileColumns, ", ")+` FROM freelance_profiles WHERE user_id = $1`, userID))
	if err != nil {
		return domain.FreelanceProfile{}, fmt.Errorf("get freelance profile: %w", err)
	}
	return profile, nil
}

type UpsertFreelanceProfileParams struct {
	BioShort *string
	Bio      *string
}

// replaces all editable fields of an existing profile, nil clears a field
func (r *FreelanceProfileRepository) UpsertFreelanceProfile(ctx context.Context, userID uuid.UUID, params UpsertFreelanceProfileParams) (domain.FreelanceProfile, error) {
	profile, err := collectOne[domain.FreelanceProfile](r.db.conn(ctx).Query(ctx, `
		INSERT INTO freelance_profiles (user_id, bio_short, bio)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id) DO UPDATE
		SET bio_short  = EXCLUDED.bio_short,
		    bio        = EXCLUDED.bio,
		    updated_at = now()
		RETURNING `+strings.Join(freelanceProfileColumns, ", "),
		userID, params.BioShort, params.Bio,
	))
	if err != nil {
		return domain.FreelanceProfile{}, fmt.Errorf("upsert freelance profile: %w", err)
	}
	return profile, nil
}

func (r *FreelanceProfileRepository) DeleteFreelanceProfile(ctx context.Context, userID uuid.UUID) error {
	tag, err := r.db.conn(ctx).Exec(ctx, `DELETE FROM freelance_profiles WHERE user_id = $1`, userID)
	if err != nil {
		return fmt.Errorf("delete freelance profile: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("delete freelance profile: %w", ErrNotFound)
	}
	return nil
}
