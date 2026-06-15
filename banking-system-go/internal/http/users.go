package api

import (
	"net/http"
	"strconv"

	"banking-system-go/internal/domain"

	"github.com/gin-gonic/gin"
)

type updateUserStatusRequest struct {
	Status string `json:"status"`
}

func (s *Server) getUserProfile(ctx *gin.Context) {
	id, ok := parseUintParam(ctx, "id")
	if !ok {
		return
	}

	requestUser, ok := currentUser(ctx)
	if !ok {
		unauthorized(ctx, "Authentication is required")
		return
	}

	if requestUser.ID != id && requestUser.Role != domain.RoleAdmin {
		forbidden(ctx, "You can only view your own profile")
		return
	}

	var user domain.User
	if err := s.db.First(&user, id).Error; err != nil {
		notFound(ctx, "User not found")
		return
	}

	ctx.JSON(http.StatusOK, toUserResponse(user))
}

func (s *Server) updateUserStatus(ctx *gin.Context) {
	id, ok := parseUintParam(ctx, "id")
	if !ok {
		return
	}

	var request updateUserStatusRequest
	if abortIfBindError(ctx, ctx.ShouldBindJSON(&request)) {
		return
	}

	if request.Status != domain.UserStatusActive && request.Status != domain.UserStatusBlocked {
		badRequest(ctx, "User status is required")
		return
	}

	var user domain.User
	if err := s.db.First(&user, id).Error; err != nil {
		notFound(ctx, "User not found")
		return
	}
	user.Status = request.Status
	if err := s.db.Save(&user).Error; err != nil {
		respondError(ctx, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	ctx.JSON(http.StatusOK, toUserResponse(user))
}

func parseUintParam(ctx *gin.Context, name string) (uint64, bool) {
	value, err := strconv.ParseUint(ctx.Param(name), 10, 64)
	if err != nil {
		badRequest(ctx, "Invalid "+name)
		return 0, false
	}
	return value, true
}
