package rest

import (
	"backend/internal/rest/gen"
	"backend/internal/service"
	"context"
)

type FreelanceProfileHandler struct {
	baseHandler
	profiles *service.FreelanceProfileService
}

func newFreelanceProfileHandler(base baseHandler, profiles *service.FreelanceProfileService) *FreelanceProfileHandler {
	return &FreelanceProfileHandler{baseHandler: base, profiles: profiles}
}

func (h *FreelanceProfileHandler) GetFreelanceProfile(ctx context.Context, request gen.GetFreelanceProfileRequestObject) (gen.GetFreelanceProfileResponseObject, error) {
	profile, err := h.profiles.GetFreelanceProfile(ctx, request.Id)
	if err != nil {
		return nil, err
	}
	return gen.GetFreelanceProfile200JSONResponse(toFreelanceProfile(profile)), nil
}

func (h *FreelanceProfileHandler) UpsertCurrentFreelanceProfile(ctx context.Context, request gen.UpsertCurrentFreelanceProfileRequestObject) (gen.UpsertCurrentFreelanceProfileResponseObject, error) {
	body := request.Body
	if err := h.validateRequest(body); err != nil {
		return nil, err
	}

	profile, err := h.profiles.UpsertFreelanceProfile(ctx, currentUserID(ctx), service.UpsertFreelanceProfileInput{
		BioShort: body.BioShort,
		Bio:      body.Bio,
	})
	if err != nil {
		return nil, err
	}
	return gen.UpsertCurrentFreelanceProfile200JSONResponse(toFreelanceProfile(profile)), nil
}

func (h *FreelanceProfileHandler) DeleteCurrentFreelanceProfile(ctx context.Context, _ gen.DeleteCurrentFreelanceProfileRequestObject) (gen.DeleteCurrentFreelanceProfileResponseObject, error) {
	if err := h.profiles.DeleteFreelanceProfile(ctx, currentUserID(ctx)); err != nil {
		return nil, err
	}
	return gen.DeleteCurrentFreelanceProfile204Response{}, nil
}
