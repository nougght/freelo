package rest

import (
	"backend/internal/rest/gen"
	"backend/internal/service"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

const keyInternalError = "internal_error"

var errorStatuses = map[string]int{
	service.KeyInsufficientBalance:      http.StatusConflict,
	service.KeyResourceNotFound:         http.StatusNotFound,
	service.KeyActionForbidden:          http.StatusForbidden,
	service.KeyStateConflict:            http.StatusConflict,
	service.KeyInvalidInput:             http.StatusBadRequest,
	service.KeyInvalidCredentials:       http.StatusUnauthorized,
	service.KeyInvalidToken:             http.StatusUnauthorized,
	service.KeyUserNotFound:             http.StatusNotFound,
	service.KeyFreelanceProfileNotFound: http.StatusNotFound,
	service.KeyEmailTaken:               http.StatusConflict,
	service.KeyUsernameTaken:            http.StatusConflict,
}

func apiError(key, message string) gen.Error {
	return gen.Error{Key: key, Message: message}
}

func handleError(ctx *gin.Context, err error) {
	var svcErr *service.Error
	if errors.As(err, &svcErr) {
		if status, ok := errorStatuses[svcErr.Key]; ok {
			ctx.JSON(status, apiError(svcErr.Key, svcErr.Error()))
			return
		}
	}
	internalError(ctx, err)
}

func internalError(ctx *gin.Context, err error) {
	log.Printf("%s %s: %v", ctx.Request.Method, ctx.FullPath(), err)
	ctx.JSON(http.StatusInternalServerError, apiError(keyInternalError, "internal server error"))
}

func invalidRequest(ctx *gin.Context, err error) {
	handleError(ctx, service.NewError(service.KeyInvalidInput, err))
}

func strictOptions() gen.StrictGinServerOptions {
	return gen.StrictGinServerOptions{
		RequestErrorHandlerFunc:  invalidRequest,
		HandlerErrorFunc:         handleError,
		ResponseErrorHandlerFunc: internalError,
	}
}
