package api

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type appError struct {
	status  int
	code    string
	message string
}

func (e appError) Error() string {
	return e.message
}

func newAppError(status int, code, message string) error {
	return appError{status: status, code: code, message: message}
}

func appBadRequest(message string) error {
	return newAppError(http.StatusBadRequest, "BAD_REQUEST", message)
}

func appForbidden(message string) error {
	return newAppError(http.StatusForbidden, "FORBIDDEN", message)
}

func appNotFound(message string) error {
	return newAppError(http.StatusNotFound, "NOT_FOUND", message)
}

func handleError(ctx *gin.Context, err error) bool {
	if err == nil {
		return false
	}

	var apiErr appError
	if errors.As(err, &apiErr) {
		respondError(ctx, apiErr.status, apiErr.code, apiErr.message)
		return true
	}

	respondError(ctx, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Something went wrong")
	return true
}

func respondError(ctx *gin.Context, status int, code, message string) {
	ctx.JSON(status, gin.H{
		"error":   code,
		"message": message,
	})
}

func badRequest(ctx *gin.Context, message string) {
	respondError(ctx, http.StatusBadRequest, "BAD_REQUEST", message)
}

func unauthorized(ctx *gin.Context, message string) {
	respondError(ctx, http.StatusUnauthorized, "UNAUTHORIZED", message)
}

func forbidden(ctx *gin.Context, message string) {
	respondError(ctx, http.StatusForbidden, "FORBIDDEN", message)
}

func notFound(ctx *gin.Context, message string) {
	respondError(ctx, http.StatusNotFound, "NOT_FOUND", message)
}

func conflict(ctx *gin.Context, message string) {
	respondError(ctx, http.StatusConflict, "CONFLICT", message)
}
