package rest

import (
	"backend/internal/rest/gen"
	"backend/internal/service"
	"context"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const userIDKey = "userID"

// operations with `security: []` in openapi.yaml, oapi-codegen does not generate scopes for them
var publicOperations = map[string]bool{
	"ListOrders":               true,
	"ListServices":             true,
	"GetRating":                true,
	"Signup":                   true,
	"Login":                    true,
	"GetUserProfile":           true,
	"GetUserProfileByUsername": true,
	"GetFreelanceProfile":      true,
}

func authMiddleware(auth *service.AuthService) gen.StrictMiddlewareFunc {
	return func(next gen.StrictHandlerFunc, operationID string) gen.StrictHandlerFunc {
		if publicOperations[operationID] {
			return next
		}
		return func(ctx *gin.Context, request any) (any, error) {
			token, _ := strings.CutPrefix(ctx.GetHeader("Authorization"), "Bearer ")
			userID, err := auth.Authenticate(token)
			if err != nil {
				return nil, err
			}

			ctx.Set(userIDKey, userID)
			return next(ctx, request)
		}
	}
}

// valid only in protected operations, after authMiddleware
func currentUserID(ctx context.Context) uuid.UUID {
	userID, _ := ctx.Value(userIDKey).(uuid.UUID)
	return userID
}
