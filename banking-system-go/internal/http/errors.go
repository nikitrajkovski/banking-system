package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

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
