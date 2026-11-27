package rest

import (
	"backend/internal/domain"
	"backend/internal/rest/gen"
	"backend/internal/service"
	"context"
)

type ReviewHandler struct {
	baseHandler
	service *service.ReviewService
}

func (h *ReviewHandler) ReviewDeal(ctx context.Context, request gen.ReviewDealRequestObject) (gen.ReviewDealResponseObject, error) {
	body := request.Body
	if err := h.validateRequest(body); err != nil {
		return nil, err
	}
	review := domain.Review{DealID: request.Id, ReviewerID: currentUserID(ctx), Rating: body.Rating, Comment: body.Comment}
	result, err := h.service.ReviewDeal(ctx, review)
	if err != nil {
		return nil, err
	}
	return gen.ReviewDeal200JSONResponse(toDeal(result)), nil
}

func (h *ReviewHandler) GetRating(ctx context.Context, request gen.GetRatingRequestObject) (gen.GetRatingResponseObject, error) {
	rating, err := h.service.GetRating(ctx, request.Id)
	if err != nil {
		return nil, err
	}
	reviews := make([]gen.Review, 0, len(rating.Reviews))
	for _, review := range rating.Reviews {
		reviews = append(reviews, toReview(review))
	}
	return gen.GetRating200JSONResponse{Average: rating.Average, Count: rating.Count, Reviews: reviews}, nil
}
