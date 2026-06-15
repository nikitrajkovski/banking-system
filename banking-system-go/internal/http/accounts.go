package api

import (
	"net/http"
	"strings"
	"time"

	"banking-system-go/internal/domain"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type openAccountRequest struct {
	AccountType string `json:"accountType"`
	Currency    string `json:"currency"`
}

type accountResponse struct {
	ID            uint64          `json:"id"`
	UserID        uint64          `json:"userId"`
	AccountNumber string          `json:"accountNumber"`
	AccountType   string          `json:"accountType"`
	Balance       decimal.Decimal `json:"balance"`
	Currency      string          `json:"currency"`
	Status        string          `json:"status"`
	Version       uint64          `json:"version"`
	CreatedAt     time.Time       `json:"createdAt"`
}

type balanceResponse struct {
	AccountID uint64          `json:"accountId"`
	Balance   decimal.Decimal `json:"balance"`
	Currency  string          `json:"currency"`
}

type transactionResponse struct {
	ID          uint64          `json:"id"`
	AccountID   uint64          `json:"accountId"`
	Type        string          `json:"type"`
	Direction   string          `json:"direction"`
	Amount      decimal.Decimal `json:"amount"`
	Currency    string          `json:"currency"`
	Status      string          `json:"status"`
	Reference   uuid.UUID       `json:"reference"`
	Description string          `json:"description"`
	CreatedAt   time.Time       `json:"createdAt"`
}

func (s *Server) openAccount(ctx *gin.Context) {
	user, ok := currentUser(ctx)
	if !ok {
		unauthorized(ctx, "Authentication is required")
		return
	}

	var request openAccountRequest
	if abortIfBindError(ctx, ctx.ShouldBindJSON(&request)) {
		return
	}

	accountType := strings.TrimSpace(strings.ToUpper(request.AccountType))
	if accountType != domain.AccountTypeChecking && accountType != domain.AccountTypeSavings {
		badRequest(ctx, "Account type is required")
		return
	}

	currency := normalizeCurrencyOrDefault(request.Currency, "MKD")
	if len(currency) != 3 {
		badRequest(ctx, "Currency must be a 3-letter code")
		return
	}

	account := domain.Account{
		UserID:        user.ID,
		AccountNumber: s.generateAccountNumber(),
		AccountType:   accountType,
		Balance:       decimal.Zero,
		Currency:      currency,
		Status:        domain.AccountStatusActive,
	}
	if err := s.db.Create(&account).Error; err != nil {
		respondError(ctx, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}
	account.User = user

	ctx.JSON(http.StatusOK, toAccountResponse(account))
}

func (s *Server) getAccount(ctx *gin.Context) {
	account, ok := s.authorizedAccount(ctx)
	if !ok {
		return
	}

	ctx.JSON(http.StatusOK, toAccountResponse(account))
}

func (s *Server) getAccountBalance(ctx *gin.Context) {
	account, ok := s.authorizedAccount(ctx)
	if !ok {
		return
	}

	ctx.JSON(http.StatusOK, balanceResponse{
		AccountID: account.ID,
		Balance:   account.Balance,
		Currency:  account.Currency,
	})
}

func (s *Server) getAccountStatement(ctx *gin.Context) {
	account, ok := s.authorizedAccount(ctx)
	if !ok {
		return
	}

	page, size := parsePagination(ctx)
	from := time.Now().AddDate(0, 0, -30)

	query := s.db.Model(&domain.Transaction{}).
		Where("account_id = ? AND created_at > ?", account.ID, from)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		respondError(ctx, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	var transactions []domain.Transaction
	if err := query.
		Order("created_at DESC").
		Offset(page * size).
		Limit(size).
		Find(&transactions).Error; err != nil {
		respondError(ctx, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	content := make([]transactionResponse, 0, len(transactions))
	for _, transaction := range transactions {
		content = append(content, toTransactionResponse(transaction))
	}

	ctx.JSON(http.StatusOK, newPageResponse(content, page, size, total))
}

func (s *Server) authorizedAccount(ctx *gin.Context) (domain.Account, bool) {
	id, ok := parseUintParam(ctx, "id")
	if !ok {
		return domain.Account{}, false
	}

	user, ok := currentUser(ctx)
	if !ok {
		unauthorized(ctx, "Authentication is required")
		return domain.Account{}, false
	}

	var account domain.Account
	if err := s.db.Preload("User").First(&account, id).Error; err != nil {
		notFound(ctx, "Account not found")
		return domain.Account{}, false
	}

	if account.UserID != user.ID && user.Role != domain.RoleAdmin {
		forbidden(ctx, "You can only access your own accounts")
		return domain.Account{}, false
	}

	return account, true
}

func (s *Server) generateAccountNumber() string {
	for {
		candidate := "ACC" + strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", ""))[:16]
		var count int64
		s.db.Model(&domain.Account{}).Where("account_number = ?", candidate).Count(&count)
		if count == 0 {
			return candidate
		}
	}
}

func normalizeCurrencyOrDefault(currency string, fallback string) string {
	normalized := strings.TrimSpace(strings.ToUpper(currency))
	if normalized == "" {
		return fallback
	}
	return normalized
}

func toAccountResponse(account domain.Account) accountResponse {
	return accountResponse{
		ID:            account.ID,
		UserID:        account.UserID,
		AccountNumber: account.AccountNumber,
		AccountType:   account.AccountType,
		Balance:       account.Balance,
		Currency:      account.Currency,
		Status:        account.Status,
		Version:       account.Version,
		CreatedAt:     account.CreatedAt,
	}
}

func toTransactionResponse(transaction domain.Transaction) transactionResponse {
	return transactionResponse{
		ID:          transaction.ID,
		AccountID:   transaction.AccountID,
		Type:        transaction.Type,
		Direction:   transaction.Direction,
		Amount:      transaction.Amount,
		Currency:    transaction.Currency,
		Status:      transaction.Status,
		Reference:   transaction.Reference,
		Description: transaction.Description,
		CreatedAt:   transaction.CreatedAt,
	}
}
