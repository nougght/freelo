package repository

import (
	"backend/internal/domain"
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

const usersEmailKey = "users_email_key"

var userColumns = []string{"id", "email", "password_hash", "created_at", "updated_at"}

type UserRepository struct {
	db db
}

func NewUserRepository(db db) *UserRepository {
	return &UserRepository{db: db}
}

type CreateUserParams struct {
	Email        string
	PasswordHash string
}

func (r *UserRepository) CreateUser(ctx context.Context, params CreateUserParams) (domain.User, error) {
	user, err := collectOne[domain.User](r.db.conn(ctx).Query(ctx, `
		INSERT INTO users (email, password_hash)
		VALUES ($1, $2)
		RETURNING `+strings.Join(userColumns, ", "),
		params.Email, params.PasswordHash,
	))
	if uniqueViolation(err) == usersEmailKey {
		err = ErrEmailExists
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("create user: %w", err)
	}
	return user, nil
}

func (r *UserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	user, err := collectOne[domain.User](r.db.conn(ctx).Query(ctx,
		`SELECT `+strings.Join(userColumns, ", ")+` FROM users WHERE id = $1`, id))
	if err != nil {
		return domain.User{}, fmt.Errorf("get user by id: %w", err)
	}
	return user, nil
}

func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	user, err := collectOne[domain.User](r.db.conn(ctx).Query(ctx,
		`SELECT `+strings.Join(userColumns, ", ")+` FROM users WHERE email = $1`, email))
	if err != nil {
		return domain.User{}, fmt.Errorf("get user by email: %w", err)
	}
	return user, nil
}
