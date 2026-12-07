package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const uniqueViolationCode = "23505"

type Repositories struct {
	Wallets           *WalletRepository
	Notifications     *NotificationRepository
	Orders            *ListingRepository
	ServiceListings   *ListingRepository
	Offers            *OfferRepository
	Deals             *DealRepository
	Reviews           *ReviewRepository
	Transactor        *Transactor
	Users             *UserRepository
	UserProfiles      *UserProfileRepository
	FreelanceProfiles *FreelanceProfileRepository
}

func New(pool *pgxpool.Pool) *Repositories {
	db := db{pool: pool}
	return &Repositories{
		Wallets:           &WalletRepository{db: db},
		Notifications:     &NotificationRepository{db: db},
		Orders:            &ListingRepository{db: db, table: "orders"},
		ServiceListings:   &ListingRepository{db: db, table: "service_listings"},
		Offers:            &OfferRepository{db: db},
		Deals:             &DealRepository{db: db},
		Reviews:           &ReviewRepository{db: db},
		Transactor:        NewTransactor(pool),
		Users:             NewUserRepository(db),
		UserProfiles:      NewUserProfileRepository(db),
		FreelanceProfiles: NewFreelanceProfileRepository(db),
	}
}

func NewPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, nil
}

type txKey struct{}

// stores the tx in ctx, repositories called with that ctx run inside it
type Transactor struct {
	pool *pgxpool.Pool
}

func NewTransactor(pool *pgxpool.Pool) *Transactor {
	return &Transactor{pool: pool}
}

// nested calls reuse the outer transaction
func (t *Transactor) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return fn(ctx)
	}
	return pgx.BeginFunc(ctx, t.pool, func(tx pgx.Tx) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

type querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

type db struct {
	pool *pgxpool.Pool
}

func (d db) conn(ctx context.Context) querier {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return d.pool
}

func collectRows[T any](rows pgx.Rows, err error) ([]T, error) {
	if err != nil {
		return nil, err
	}
	return pgx.AppendRows(make([]T, 0), rows, pgx.RowToStructByName[T])
}

func collectOne[T any](rows pgx.Rows, err error) (T, error) {
	if err != nil {
		var zero T
		return zero, err
	}
	value, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[T])
	if errors.Is(err, pgx.ErrNoRows) {
		return value, ErrNotFound
	}
	return value, err
}

func uniqueViolation(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolationCode {
		return pgErr.ConstraintName
	}
	return ""
}
