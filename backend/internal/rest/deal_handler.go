package rest

import (
	"backend/internal/rest/gen"
	"backend/internal/service"
	"context"
)

type DealHandler struct {
	baseHandler
	service *service.DealService
}

func (h *DealHandler) ListDeals(ctx context.Context, request gen.ListDealsRequestObject) (gen.ListDealsResponseObject, error) {
	result, err := h.service.ListDeals(ctx, currentUserID(ctx))
	if err != nil {
		return nil, err
	}
	response := make(gen.ListDeals200JSONResponse, 0, len(result))
	for _, value := range result {
		response = append(response, toDeal(value))
	}
	return response, nil
}

func (h *DealHandler) FundDeal(ctx context.Context, request gen.FundDealRequestObject) (gen.FundDealResponseObject, error) {
	result, err := h.service.FundDeal(ctx, currentUserID(ctx), request.Id)
	if err != nil {
		return nil, err
	}
	return gen.FundDeal200JSONResponse(toDeal(result)), nil
}

func (h *DealHandler) DeliverDeal(ctx context.Context, request gen.DeliverDealRequestObject) (gen.DeliverDealResponseObject, error) {
	result, err := h.service.DeliverDeal(ctx, currentUserID(ctx), request.Id)
	if err != nil {
		return nil, err
	}
	return gen.DeliverDeal200JSONResponse(toDeal(result)), nil
}

func (h *DealHandler) ReleaseDeal(ctx context.Context, request gen.ReleaseDealRequestObject) (gen.ReleaseDealResponseObject, error) {
	result, err := h.service.ReleaseDeal(ctx, currentUserID(ctx), request.Id)
	if err != nil {
		return nil, err
	}
	return gen.ReleaseDeal200JSONResponse(toDeal(result)), nil
}

func (h *DealHandler) RefundDeal(ctx context.Context, request gen.RefundDealRequestObject) (gen.RefundDealResponseObject, error) {
	result, err := h.service.RefundDeal(ctx, currentUserID(ctx), request.Id)
	if err != nil {
		return nil, err
	}
	return gen.RefundDeal200JSONResponse(toDeal(result)), nil
}
