package api

import (
	"errors"
	"net/http"
	"strings"

	"banking-system-go/internal/domain"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type registerRequest struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Email     string `json:"email"`
	Password  string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type userResponse struct {
	ID        uint64 `json:"id"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	Status    string `json:"status"`
}

func (s *Server) register(ctx *gin.Context) {
	var request registerRequest
	if abortIfBindError(ctx, ctx.ShouldBindJSON(&request)) {
		return
	}

	if strings.TrimSpace(request.FirstName) == "" ||
		strings.TrimSpace(request.LastName) == "" ||
		strings.TrimSpace(request.Email) == "" ||
		request.Password == "" {
		badRequest(ctx, "First name, last name, email, and password are required")
		return
	}

	var existing domain.User
	err := s.db.Where("email = ?", strings.TrimSpace(request.Email)).First(&existing).Error
	if err == nil {
		conflict(ctx, "Email is already registered")
		return
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		respondError(ctx, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	user := domain.User{
		FirstName:    strings.TrimSpace(request.FirstName),
		LastName:     strings.TrimSpace(request.LastName),
		Email:        strings.TrimSpace(request.Email),
		PasswordHash: string(passwordHash),
		Role:         domain.RoleCustomer,
		Status:       domain.UserStatusActive,
	}
	if err := s.db.Create(&user).Error; err != nil {
		conflict(ctx, "Email is already registered")
		return
	}

	token, err := s.generateToken(user)
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	ctx.String(http.StatusOK, token)
}

func (s *Server) login(ctx *gin.Context) {
	var request loginRequest
	if abortIfBindError(ctx, ctx.ShouldBindJSON(&request)) {
		return
	}

	var user domain.User
	if err := s.db.Where("email = ?", strings.TrimSpace(request.Email)).First(&user).Error; err != nil {
		unauthorized(ctx, "Bad credentials")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(request.Password)); err != nil {
		unauthorized(ctx, "Bad credentials")
		return
	}

	if user.Status == domain.UserStatusBlocked {
		forbidden(ctx, "User is blocked")
		return
	}

	token, err := s.generateToken(user)
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	ctx.String(http.StatusOK, token)
}

func (s *Server) me(ctx *gin.Context) {
	user, ok := currentUser(ctx)
	if !ok {
		unauthorized(ctx, "Authentication is required")
		return
	}
	ctx.JSON(http.StatusOK, toUserResponse(user))
}

func toUserResponse(user domain.User) userResponse {
	return userResponse{
		ID:        user.ID,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Email:     user.Email,
		Role:      user.Role,
		Status:    user.Status,
	}
}
