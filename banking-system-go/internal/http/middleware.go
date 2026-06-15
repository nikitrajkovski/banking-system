package api

import (
	"encoding/base64"
	"net/http"
	"strings"
	"time"

	"banking-system-go/internal/domain"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const currentUserKey = "currentUser"

type authClaims struct {
	ID     uint64 `json:"id"`
	Role   string `json:"role"`
	Status string `json:"status"`
	jwt.RegisteredClaims
}

func (s *Server) authMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			unauthorized(ctx, "Missing bearer token")
			ctx.Abort()
			return
		}

		tokenText := strings.TrimPrefix(authHeader, "Bearer ")
		claims := &authClaims{}
		token, err := jwt.ParseWithClaims(tokenText, claims, func(token *jwt.Token) (any, error) {
			return s.jwtSecret(), nil
		})
		if err != nil || !token.Valid {
			unauthorized(ctx, "Invalid or expired token")
			ctx.Abort()
			return
		}

		var user domain.User
		if err := s.db.Where("email = ?", claims.Subject).First(&user).Error; err != nil {
			unauthorized(ctx, "Invalid or expired token")
			ctx.Abort()
			return
		}
		if user.Status != domain.UserStatusActive {
			unauthorized(ctx, "User account is not active")
			ctx.Abort()
			return
		}

		ctx.Set(currentUserKey, user)
		ctx.Next()
	}
}

func requireAdmin() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		user, ok := currentUser(ctx)
		if !ok || user.Role != domain.RoleAdmin {
			forbidden(ctx, "Admin role is required")
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}

func currentUser(ctx *gin.Context) (domain.User, bool) {
	value, exists := ctx.Get(currentUserKey)
	if !exists {
		return domain.User{}, false
	}
	user, ok := value.(domain.User)
	return user, ok
}

func (s *Server) generateToken(user domain.User) (string, error) {
	claims := authClaims{
		ID:     user.ID,
		Role:   user.Role,
		Status: user.Status,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.Email,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}

	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.jwtSecret())
}

func (s *Server) jwtSecret() []byte {
	decoded, err := base64.StdEncoding.DecodeString(s.config.JWTSecret)
	if err == nil && len(decoded) > 0 {
		return decoded
	}
	return []byte(s.config.JWTSecret)
}

func abortIfBindError(ctx *gin.Context, err error) bool {
	if err == nil {
		return false
	}
	respondError(ctx, http.StatusBadRequest, "BAD_REQUEST", "Invalid request body")
	ctx.Abort()
	return true
}
