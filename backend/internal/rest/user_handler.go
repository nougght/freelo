package rest

import (
	"backend/internal/rest/gen"
	"backend/internal/service"
	"context"
)

type UserHandler struct {
	baseHandler
	users *service.UserService
}

func newUserHandler(base baseHandler, users *service.UserService) *UserHandler {
	return &UserHandler{baseHandler: base, users: users}
}

func (h *UserHandler) GetCurrentUser(ctx context.Context, _ gen.GetCurrentUserRequestObject) (gen.GetCurrentUserResponseObject, error) {
	user, err := h.users.GetUser(ctx, currentUserID(ctx))
	if err != nil {
		return nil, err
	}
	return gen.GetCurrentUser200JSONResponse(toUser(user)), nil
}

func (h *UserHandler) UpdateCurrentUserProfile(ctx context.Context, request gen.UpdateCurrentUserProfileRequestObject) (gen.UpdateCurrentUserProfileResponseObject, error) {
	body := request.Body
	if err := h.validateRequest(body); err != nil {
		return nil, err
	}

	profile, err := h.users.UpdateUserProfile(ctx, currentUserID(ctx), service.UpdateUserProfileInput{
		DisplayName: body.DisplayName,
		Username:    body.Username,
	})
	if err != nil {
		return nil, err
	}
	return gen.UpdateCurrentUserProfile200JSONResponse(toUserProfile(profile)), nil
}

func (h *UserHandler) GetUserProfile(ctx context.Context, request gen.GetUserProfileRequestObject) (gen.GetUserProfileResponseObject, error) {
	profile, err := h.users.GetUserProfile(ctx, request.Id, withFreelanceProfile(request.Params.WithFreelanceProfile))
	if err != nil {
		return nil, err
	}
	return gen.GetUserProfile200JSONResponse(toPublicUserProfile(profile)), nil
}

func (h *UserHandler) GetUserProfileByUsername(ctx context.Context, request gen.GetUserProfileByUsernameRequestObject) (gen.GetUserProfileByUsernameResponseObject, error) {
	profile, err := h.users.GetUserProfileByUsername(ctx, request.Username, withFreelanceProfile(request.Params.WithFreelanceProfile))
	if err != nil {
		return nil, err
	}
	return gen.GetUserProfileByUsername200JSONResponse(toPublicUserProfile(profile)), nil
}

func withFreelanceProfile(param *gen.WithFreelanceProfile) bool {
	return param != nil && *param
}
