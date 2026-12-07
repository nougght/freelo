package rest

import (
	"backend/internal/rest/gen"
	"backend/internal/service"
	"context"
	"errors"
)

type WalletHandler struct {
	service *service.WalletService
}

func (h *WalletHandler) GetWallet(ctx context.Context, _ gen.GetWalletRequestObject) (gen.GetWalletResponseObject, error) {
	wallet, entries, err := h.service.Get(ctx, currentUserID(ctx))
	if err != nil {
		return nil, err
	}
	result := gen.GetWallet200JSONResponse{Available: wallet.Available, Reserved: wallet.Reserved, Entries: make([]gen.WalletEntry, 0, len(entries))}
	for _, entry := range entries {
		result.Entries = append(result.Entries, gen.WalletEntry{
			Id: entry.ID, DealId: entry.DealID, Kind: gen.WalletEntryKind(entry.Kind), Amount: entry.Amount, CreatedAt: entry.CreatedAt,
		})
	}
	return result, nil
}

func (h *WalletHandler) TopUpWallet(ctx context.Context, request gen.TopUpWalletRequestObject) (gen.TopUpWalletResponseObject, error) {
	if request.Body == nil {
		return nil, service.NewError(service.KeyInvalidInput, errors.New("request body is required"))
	}
	if err := h.service.TopUp(ctx, currentUserID(ctx), request.Body.RequestId, request.Body.Amount); err != nil {
		return nil, err
	}
	return gen.TopUpWallet204Response{}, nil
}
