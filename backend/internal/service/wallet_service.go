package service

import (
	"backend/internal/domain"
	"backend/internal/repository"
	"context"
	"errors"

	"github.com/google/uuid"
)

type WalletRepository interface {
	Get(context.Context, uuid.UUID) (domain.Wallet, error)
	Entries(context.Context, uuid.UUID) ([]domain.WalletEntry, error)
	TopUp(context.Context, uuid.UUID, uuid.UUID, int64) error
}

type WalletService struct {
	tx      Transactor
	wallets WalletRepository
}

func (s *WalletService) Get(ctx context.Context, userID uuid.UUID) (domain.Wallet, []domain.WalletEntry, error) {
	wallet, err := s.wallets.Get(ctx, userID)
	if err != nil {
		return wallet, nil, err
	}
	entries, err := s.wallets.Entries(ctx, userID)
	return wallet, entries, err
}

func (s *WalletService) TopUp(ctx context.Context, userID, requestID uuid.UUID, amount int64) error {
	if requestID == uuid.Nil || amount < 1 || amount > 1_000_000_000 {
		return invalidInput("invalid top-up amount or request ID")
	}
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		return s.wallets.TopUp(ctx, userID, requestID, amount)
	})
	if errors.Is(err, repository.ErrDuplicateAction) {
		return errStateConflict
	}
	return err
}
