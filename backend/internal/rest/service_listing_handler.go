package rest

import (
	"backend/internal/domain"
	"backend/internal/rest/gen"
	"backend/internal/service"
	"context"
)

type ServiceListingHandler struct {
	baseHandler
	service *service.ServiceListingService
}

func (h *ServiceListingHandler) ListServices(ctx context.Context, request gen.ListServicesRequestObject) (gen.ListServicesResponseObject, error) {
	result, err := h.service.ListServices(ctx)
	if err != nil {
		return nil, err
	}
	response := make(gen.ListServices200JSONResponse, 0, len(result))
	for _, value := range result {
		response = append(response, toListing(value))
	}
	return response, nil
}

func (h *ServiceListingHandler) CreateService(ctx context.Context, request gen.CreateServiceRequestObject) (gen.CreateServiceResponseObject, error) {
	body := request.Body
	if err := h.validateRequest(body); err != nil {
		return nil, err
	}
	listing := domain.Listing{OwnerID: currentUserID(ctx), Title: body.Title, Description: body.Description, Amount: body.Amount}
	result, err := h.service.CreateService(ctx, listing)
	if err != nil {
		return nil, err
	}
	return gen.CreateService201JSONResponse(toListing(result)), nil
}

func (h *ServiceListingHandler) BuyService(ctx context.Context, request gen.BuyServiceRequestObject) (gen.BuyServiceResponseObject, error) {
	result, err := h.service.BuyService(ctx, currentUserID(ctx), request.Id)
	if err != nil {
		return nil, err
	}
	return gen.BuyService201JSONResponse(toDeal(result)), nil
}
