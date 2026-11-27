package rest

import (
	"backend/internal/domain"
	"backend/internal/rest/gen"
	"backend/internal/service"
	"context"
)

type OrderHandler struct {
	baseHandler
	service *service.OrderService
}

func (h *OrderHandler) ListOrders(ctx context.Context, request gen.ListOrdersRequestObject) (gen.ListOrdersResponseObject, error) {
	result, err := h.service.ListOrders(ctx)
	if err != nil {
		return nil, err
	}
	response := make(gen.ListOrders200JSONResponse, 0, len(result))
	for _, value := range result {
		response = append(response, toListing(value))
	}
	return response, nil
}

func (h *OrderHandler) CreateOrder(ctx context.Context, request gen.CreateOrderRequestObject) (gen.CreateOrderResponseObject, error) {
	body := request.Body
	if err := h.validateRequest(body); err != nil {
		return nil, err
	}
	listing := domain.Listing{OwnerID: currentUserID(ctx), Title: body.Title, Description: body.Description, Amount: body.Amount}
	result, err := h.service.CreateOrder(ctx, listing)
	if err != nil {
		return nil, err
	}
	return gen.CreateOrder201JSONResponse(toListing(result)), nil
}
