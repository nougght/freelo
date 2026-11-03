package rest

import (
	"backend/internal/config"
	"backend/internal/rest/gen"
	"backend/internal/service"

	"github.com/go-playground/validator/v10"
)

var _ gen.StrictServerInterface = (*Handler)(nil)

type Handler struct {
	*AuthHandler
	*UserHandler
	*FreelanceProfileHandler
}

func newHandler(cfg *config.Config, services *service.Services) *Handler {
	base := baseHandler{validate: validator.New(validator.WithRequiredStructEnabled())}
	return &Handler{
		AuthHandler:             newAuthHandler(base, services.Auth),
		UserHandler:             newUserHandler(base, services.Users),
		FreelanceProfileHandler: newFreelanceProfileHandler(base, services.FreelanceProfiles),
	}
}

type baseHandler struct {
	validate *validator.Validate
}

func (b baseHandler) validateRequest(body any) error {
	if err := b.validate.Struct(body); err != nil {
		return service.NewError(service.KeyInvalidInput, err)
	}
	return nil
}
