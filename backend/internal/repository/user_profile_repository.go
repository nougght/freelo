package repository

import (
	"backend/internal/domain"
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

const userProfilesUsernameKey = "user_profiles_username_key"

var userProfileColumns = []string{"user_id", "username", "display_name", "client_rating_avg", "client_rating_count"}

type UserProfileRepository struct {
	db db
}

func NewUserProfileRepository(db db) *UserProfileRepository {
	return &UserProfileRepository{db: db}
}

type CreateUserProfileParams struct {
	UserID      uuid.UUID
	Username    string
	DisplayName string
}

func (r *UserProfileRepository) CreateUserProfile(ctx context.Context, params CreateUserProfileParams) (domain.UserProfile, error) {
	profile, err := collectOne[domain.UserProfile](r.db.conn(ctx).Query(ctx, `
		INSERT INTO user_profiles (user_id, username, display_name)
		VALUES ($1, $2, $3)
		RETURNING `+strings.Join(userProfileColumns, ", "),
		params.UserID, params.Username, params.DisplayName,
	))
	if err != nil {
		return domain.UserProfile{}, fmt.Errorf("create user profile: %w", mapUserProfileError(err))
	}
	return profile, nil
}

func (r *UserProfileRepository) GetUserProfileByUserID(ctx context.Context, userID uuid.UUID) (domain.UserProfile, error) {
	profile, err := collectOne[domain.UserProfile](r.db.conn(ctx).Query(ctx,
		`SELECT `+strings.Join(userProfileColumns, ", ")+` FROM user_profiles WHERE user_id = $1`, userID))
	if err != nil {
		return domain.UserProfile{}, fmt.Errorf("get user profile by user id: %w", err)
	}
	return profile, nil
}

func (r *UserProfileRepository) GetUserProfileByUsername(ctx context.Context, username string) (domain.UserProfile, error) {
	profile, err := collectOne[domain.UserProfile](r.db.conn(ctx).Query(ctx,
		`SELECT `+strings.Join(userProfileColumns, ", ")+` FROM user_profiles WHERE username = $1`, username))
	if err != nil {
		return domain.UserProfile{}, fmt.Errorf("get user profile by username: %w", err)
	}
	return profile, nil
}

type UpdateUserProfileParams struct {
	DisplayName *string
	Username    *string
}

// nil fields are left unchanged
func (r *UserProfileRepository) UpdateUserProfile(ctx context.Context, userID uuid.UUID, params UpdateUserProfileParams) (domain.UserProfile, error) {
	profile, err := collectOne[domain.UserProfile](r.db.conn(ctx).Query(ctx, `
		UPDATE user_profiles
		SET display_name = COALESCE($2, display_name),
		    username     = COALESCE($3, username)
		WHERE user_id = $1
		RETURNING `+strings.Join(userProfileColumns, ", "),
		userID, params.DisplayName, params.Username,
	))
	if err != nil {
		return domain.UserProfile{}, fmt.Errorf("update user profile: %w", mapUserProfileError(err))
	}
	return profile, nil
}

func mapUserProfileError(err error) error {
	if uniqueViolation(err) == userProfilesUsernameKey {
		return ErrUsernameExists
	}
	return err
}
