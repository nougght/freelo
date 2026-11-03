package rest

import (
	"backend/internal/rest/gen"
	"backend/internal/service"
	"context"
)

const tokenType = "Bearer"

type AuthHandler struct {
	baseHandler
	auth *service.AuthService
}

func newAuthHandler(base baseHandler, auth *service.AuthService) *AuthHandler {
	return &AuthHandler{baseHandler: base, auth: auth}
}

func (h *AuthHandler) Signup(ctx context.Context, request gen.SignupRequestObject) (gen.SignupResponseObject, error) {
	body := request.Body
	if err := h.validateRequest(body); err != nil {
		return nil, err
	}

	result, err := h.auth.Signup(ctx, service.SignupInput{
		Email:       body.Email,
		Password:    *body.Password,
		DisplayName: body.DisplayName,
		Username:    body.Username,
	})
	if err != nil {
		return nil, err
	}
	return gen.Signup201JSONResponse(toAuthResponse(result)), nil
}

func (h *AuthHandler) Login(ctx context.Context, request gen.LoginRequestObject) (gen.LoginResponseObject, error) {
	body := request.Body
	if err := h.validateRequest(body); err != nil {
		return nil, err
	}

	result, err := h.auth.Login(ctx, body.Email, *body.Password)
	if err != nil {
		return nil, err
	}
	return gen.Login200JSONResponse(toAuthResponse(result)), nil
}

func toAuthResponse(r service.AuthResult) gen.AuthResponse {
	return gen.AuthResponse{
		AccessToken: r.AccessToken,
		TokenType:   tokenType,
		ExpiresIn:   r.ExpiresIn,
		User:        toUser(r.User),
	}
}
