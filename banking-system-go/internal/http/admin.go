package api

import (
	"net/http"
	"strconv"
	"time"

	"banking-system-go/internal/domain"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type fraudCheckResponse struct {
	ID            uint64          `json:"id"`
	TransactionID uint64          `json:"transactionId"`
	RiskScore     decimal.Decimal `json:"riskScore"`
	Decision      string          `json:"decision"`
	CreatedAt     time.Time       `json:"createdAt"`
}

type auditLogResponse struct {
	ID         uint64         `json:"id"`
	UserID     *uint64        `json:"userId"`
	Action     string         `json:"action"`
	EntityType string         `json:"entityType"`
	EntityID   *uint64        `json:"entityId"`
	Metadata   domain.JSONMap `json:"metadata"`
	CreatedAt  time.Time      `json:"createdAt"`
}

type adminStatsResponse struct {
	Users        int64 `json:"users"`
	Accounts     int64 `json:"accounts"`
	Transactions int64 `json:"transactions"`
	Transfers    int64 `json:"transfers"`
	Merchants    int64 `json:"merchants"`
	Purchases    int64 `json:"purchases"`
	FraudChecks  int64 `json:"fraudChecks"`
	AuditLogs    int64 `json:"auditLogs"`
}

func (s *Server) listFraudChecks(ctx *gin.Context) {
	page, size := parsePagination(ctx)
	query := s.db.Model(&domain.FraudCheck{})
	if decision := ctx.Query("decision"); decision != "" {
		query = query.Where("decision = ?", decision)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		respondError(ctx, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	var checks []domain.FraudCheck
	if err := query.Order("created_at DESC").
		Offset(page * size).
		Limit(size).
		Find(&checks).Error; err != nil {
		respondError(ctx, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	content := make([]fraudCheckResponse, 0, len(checks))
	for _, check := range checks {
		content = append(content, fraudCheckResponse{
			ID:            check.ID,
			TransactionID: check.TransactionID,
			RiskScore:     check.RiskScore,
			Decision:      check.Decision,
			CreatedAt:     check.CreatedAt,
		})
	}
	ctx.JSON(http.StatusOK, newPageResponse(content, page, size, total))
}

func (s *Server) listAuditLogs(ctx *gin.Context) {
	page, size := parsePagination(ctx)
	query := s.db.Model(&domain.AuditLog{})

	if userIDRaw := ctx.Query("userId"); userIDRaw != "" {
		userID, err := strconv.ParseUint(userIDRaw, 10, 64)
		if err != nil {
			badRequest(ctx, "Invalid userId")
			return
		}
		query = query.Where("user_id = ?", userID)
	} else if entityType := ctx.Query("entityType"); entityType != "" && ctx.Query("entityId") != "" {
		entityID, err := strconv.ParseUint(ctx.Query("entityId"), 10, 64)
		if err != nil {
			badRequest(ctx, "Invalid entityId")
			return
		}
		query = query.Where("entity_type = ? AND entity_id = ?", entityType, entityID)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		respondError(ctx, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	var logs []domain.AuditLog
	if err := query.Order("created_at DESC").
		Offset(page * size).
		Limit(size).
		Find(&logs).Error; err != nil {
		respondError(ctx, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	content := make([]auditLogResponse, 0, len(logs))
	for _, log := range logs {
		content = append(content, auditLogResponse{
			ID:         log.ID,
			UserID:     log.UserID,
			Action:     log.Action,
			EntityType: log.EntityType,
			EntityID:   log.EntityID,
			Metadata:   log.Metadata,
			CreatedAt:  log.CreatedAt,
		})
	}
	ctx.JSON(http.StatusOK, newPageResponse(content, page, size, total))
}

func (s *Server) freezeAccount(ctx *gin.Context) {
	s.updateAccountStatus(ctx, domain.AccountStatusFrozen, "ACCOUNT_FREEZE")
}

func (s *Server) activateAccount(ctx *gin.Context) {
	s.updateAccountStatus(ctx, domain.AccountStatusActive, "ACCOUNT_ACTIVATE")
}

func (s *Server) updateAccountStatus(ctx *gin.Context, status string, action string) {
	accountID, ok := parseUintParam(ctx, "id")
	if !ok {
		return
	}
	user, ok := currentUser(ctx)
	if !ok {
		unauthorized(ctx, "Authentication is required")
		return
	}

	var account domain.Account
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Preload("User").First(&account, accountID).Error; err != nil {
			return appNotFound("Account not found")
		}
		account.Status = status
		account.Version++
		if err := tx.Save(&account).Error; err != nil {
			return err
		}

		entityID := account.ID
		log := domain.AuditLog{
			UserID:     &user.ID,
			Action:     action,
			EntityType: "ACCOUNT",
			EntityID:   &entityID,
			Metadata: domain.JSONMap{
				"status": status,
			},
		}
		return tx.Create(&log).Error
	})
	if handleError(ctx, err) {
		return
	}

	ctx.JSON(http.StatusOK, toAccountResponse(account))
}

func (s *Server) getAdminStats(ctx *gin.Context) {
	response := adminStatsResponse{}
	s.db.Model(&domain.User{}).Count(&response.Users)
	s.db.Model(&domain.Account{}).Count(&response.Accounts)
	s.db.Model(&domain.Transaction{}).Count(&response.Transactions)
	s.db.Model(&domain.Transfer{}).Count(&response.Transfers)
	s.db.Model(&domain.Merchant{}).Count(&response.Merchants)
	s.db.Model(&domain.Purchase{}).Count(&response.Purchases)
	s.db.Model(&domain.FraudCheck{}).Count(&response.FraudChecks)
	s.db.Model(&domain.AuditLog{}).Count(&response.AuditLogs)

	ctx.JSON(http.StatusOK, response)
}
