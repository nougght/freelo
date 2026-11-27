package rest

import (
	"backend/internal/domain"
	"backend/internal/rest/gen"
	"backend/internal/service"
	"context"
)

type OfferHandler struct {
	baseHandler
	service *service.OfferService
}

func (h *OfferHandler) ListOffers(ctx context.Context, request gen.ListOffersRequestObject) (gen.ListOffersResponseObject, error) {
	result, err := h.service.ListOffers(ctx, currentUserID(ctx), request.Id)
	if err != nil {
		return nil, err
	}
	response := make(gen.ListOffers200JSONResponse, 0, len(result))
	for _, value := range result {
		response = append(response, toOffer(value))
	}
	return response, nil
}

func (h *OfferHandler) CreateOffer(ctx context.Context, request gen.CreateOfferRequestObject) (gen.CreateOfferResponseObject, error) {
	body := request.Body
	if err := h.validateRequest(body); err != nil {
		return nil, err
	}
	offer := domain.Offer{OrderID: request.Id, FreelancerID: currentUserID(ctx), Message: body.Message, Amount: body.Amount}
	result, err := h.service.CreateOffer(ctx, offer)
	if err != nil {
		return nil, err
	}
	return gen.CreateOffer201JSONResponse(toOffer(result)), nil
}

func (h *OfferHandler) AcceptOffer(ctx context.Context, request gen.AcceptOfferRequestObject) (gen.AcceptOfferResponseObject, error) {
	result, err := h.service.AcceptOffer(ctx, currentUserID(ctx), request.Id)
	if err != nil {
		return nil, err
	}
	return gen.AcceptOffer201JSONResponse(toDeal(result)), nil
}
