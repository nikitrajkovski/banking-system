package api

import (
	"net/http"
	"strings"
	"time"

	"banking-system-go/internal/domain"

	"github.com/gin-gonic/gin"
)

type merchantRequest struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	Status   string `json:"status"`
}

type merchantResponse struct {
	ID        uint64    `json:"id"`
	Name      string    `json:"name"`
	Category  string    `json:"category"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

func (s *Server) listMerchants(ctx *gin.Context) {
	var merchants []domain.Merchant
	if err := s.db.Find(&merchants).Error; err != nil {
		respondError(ctx, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	response := make([]merchantResponse, 0, len(merchants))
	for _, merchant := range merchants {
		response = append(response, toMerchantResponse(merchant))
	}
	ctx.JSON(http.StatusOK, response)
}

func (s *Server) createMerchant(ctx *gin.Context) {
	var request merchantRequest
	if abortIfBindError(ctx, ctx.ShouldBindJSON(&request)) {
		return
	}
	if strings.TrimSpace(request.Name) == "" {
		badRequest(ctx, "Merchant name is required")
		return
	}

	status := strings.TrimSpace(strings.ToUpper(request.Status))
	if status == "" {
		status = domain.MerchantStatusActive
	}

	merchant := domain.Merchant{
		Name:     strings.TrimSpace(request.Name),
		Category: strings.TrimSpace(request.Category),
		Status:   status,
	}
	if err := s.db.Create(&merchant).Error; err != nil {
		respondError(ctx, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	ctx.JSON(http.StatusOK, toMerchantResponse(merchant))
}

func toMerchantResponse(merchant domain.Merchant) merchantResponse {
	return merchantResponse{
		ID:        merchant.ID,
		Name:      merchant.Name,
		Category:  merchant.Category,
		Status:    merchant.Status,
		CreatedAt: merchant.CreatedAt,
	}
}
