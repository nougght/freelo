package repository

import (
	"backend/internal/domain"
	"context"
	"errors"

	"github.com/google/uuid"
)

type WalletRepository struct{ db db }

var ErrInsufficientBalance = errors.New("insufficient available balance")

func (r *WalletRepository) Get(ctx context.Context, userID uuid.UUID) (domain.Wallet, error) {
	wallet, err := collectOne[domain.Wallet](r.db.conn(ctx).Query(ctx,
		"SELECT available, reserved FROM wallets WHERE user_id = $1", userID))
	if errors.Is(err, ErrNotFound) {
		return domain.Wallet{}, nil
	}
	return wallet, err
}

func (r *WalletRepository) Entries(ctx context.Context, userID uuid.UUID) ([]domain.WalletEntry, error) {
	return collectRows[domain.WalletEntry](r.db.conn(ctx).Query(ctx,
		"SELECT id, deal_id, kind, amount, created_at FROM wallet_entries WHERE user_id = $1 ORDER BY created_at DESC, id DESC LIMIT 50", userID))
}

func (r *WalletRepository) TopUp(ctx context.Context, userID, requestID uuid.UUID, amount int64) error {
	db := r.db.conn(ctx)
	inserted, err := db.Exec(ctx, `
		INSERT INTO wallet_entries (user_id, request_id, kind, amount) VALUES ($1, $2, 'top_up', $3)
		ON CONFLICT (user_id, request_id) DO NOTHING`, userID, requestID, amount)
	if err != nil {
		return err
	}
	if inserted.RowsAffected() == 0 {
		type topUp struct{ Amount int64 }
		existing, err := collectOne[topUp](db.Query(ctx,
			"SELECT amount FROM wallet_entries WHERE user_id = $1 AND request_id = $2", userID, requestID))
		if err == nil && existing.Amount != amount {
			return ErrDuplicateAction
		}
		return err
	}
	return r.credit(ctx, userID, amount)
}

func (r *WalletRepository) Hold(ctx context.Context, deal domain.Deal) error {
	db := r.db.conn(ctx)
	changed, err := db.Exec(ctx, `
		UPDATE wallets SET available = available - $2, reserved = reserved + $2
		WHERE user_id = $1 AND available >= $2`, deal.CustomerID, deal.Amount)
	if err != nil {
		return err
	}
	if changed.RowsAffected() == 0 {
		return ErrInsufficientBalance
	}
	if _, err := db.Exec(ctx, "INSERT INTO escrow_holds (deal_id, customer_id, amount, state) VALUES ($1, $2, $3, 'held')", deal.ID, deal.CustomerID, deal.Amount); err != nil {
		return err
	}
	return r.addEntry(ctx, deal.CustomerID, deal.ID, "hold", deal.Amount)
}

func (r *WalletRepository) Settle(ctx context.Context, deal domain.Deal, refund bool) error {
	state, recipient, kind := "paid", deal.FreelancerID, "income"
	if refund {
		state, recipient, kind = "refunded", deal.CustomerID, "refund"
	}
	db := r.db.conn(ctx)
	changed, err := db.Exec(ctx, `
		UPDATE escrow_holds SET state = $2
		WHERE deal_id = $1 AND state = 'held' AND customer_id = $3 AND amount = $4`, deal.ID, state, deal.CustomerID, deal.Amount)
	if err != nil {
		return err
	}
	if changed.RowsAffected() != 1 {
		return errors.New("active escrow hold missing")
	}
	if !refund {
		// lock wallets in the same order when users pay each other concurrently
		if _, err := db.Exec(ctx, "INSERT INTO wallets (user_id, available, reserved) VALUES ($1, 0, 0) ON CONFLICT DO NOTHING", recipient); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "SELECT user_id FROM wallets WHERE user_id IN ($1, $2) ORDER BY user_id FOR UPDATE", deal.CustomerID, recipient); err != nil {
			return err
		}
	}
	changed, err = db.Exec(ctx, "UPDATE wallets SET reserved = reserved - $2 WHERE user_id = $1 AND reserved >= $2", deal.CustomerID, deal.Amount)
	if err != nil {
		return err
	}
	if changed.RowsAffected() != 1 {
		return errors.New("reserved balance missing")
	}
	if err := r.credit(ctx, recipient, deal.Amount); err != nil {
		return err
	}
	if !refund {
		if err := r.addEntry(ctx, deal.CustomerID, deal.ID, "release", deal.Amount); err != nil {
			return err
		}
	}
	return r.addEntry(ctx, recipient, deal.ID, kind, deal.Amount)
}

func (r *WalletRepository) credit(ctx context.Context, userID uuid.UUID, amount int64) error {
	_, err := r.db.conn(ctx).Exec(ctx, `
		INSERT INTO wallets (user_id, available, reserved) VALUES ($1, $2, 0)
		ON CONFLICT (user_id) DO UPDATE SET available = wallets.available + EXCLUDED.available`, userID, amount)
	return err
}

func (r *WalletRepository) addEntry(ctx context.Context, userID, dealID uuid.UUID, kind string, amount int64) error {
	_, err := r.db.conn(ctx).Exec(ctx,
		"INSERT INTO wallet_entries (user_id, deal_id, kind, amount) VALUES ($1, $2, $3, $4)", userID, dealID, kind, amount)
	return err
}
