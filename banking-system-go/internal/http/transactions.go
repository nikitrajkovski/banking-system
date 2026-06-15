package api

import (
	"net/http"
	"strconv"
	"strings"

	"banking-system-go/internal/domain"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type moneyMovementRequest struct {
	AccountID   uint64          `json:"accountId"`
	Amount      decimal.Decimal `json:"amount"`
	Currency    string          `json:"currency"`
	Description string          `json:"description"`
}

func (s *Server) deposit(ctx *gin.Context) {
	var request moneyMovementRequest
	if abortIfBindError(ctx, ctx.ShouldBindJSON(&request)) {
		return
	}

	user, ok := currentUser(ctx)
	if !ok {
		unauthorized(ctx, "Authentication is required")
		return
	}

	var transaction domain.Transaction
	err := s.db.Transaction(func(tx *gorm.DB) error {
		account, err := s.lockedAuthorizedAccount(tx, request.AccountID, user)
		if err != nil {
			return err
		}

		amount, err := validateAmount(request.Amount)
		if err != nil {
			return err
		}
		currency, err := normalizeAccountCurrency(request.Currency, account)
		if err != nil {
			return err
		}

		account.Balance = account.Balance.Add(amount)
		account.Version++
		if err := tx.Save(&account).Error; err != nil {
			return err
		}

		transaction, err = s.saveTransaction(tx, account, domain.TransactionTypeDeposit, domain.TransactionDirectionCredit, amount, currency, request.Description)
		if err != nil {
			return err
		}
		if err := s.auditMoneyMovement(tx, user.ID, "TRANSACTION_DEPOSIT", transaction); err != nil {
			return err
		}
		return s.reviewFraudIfRequired(tx, transaction)
	})
	if handleError(ctx, err) {
		return
	}

	ctx.JSON(http.StatusOK, toTransactionResponse(transaction))
}

func (s *Server) withdraw(ctx *gin.Context) {
	var request moneyMovementRequest
	if abortIfBindError(ctx, ctx.ShouldBindJSON(&request)) {
		return
	}

	user, ok := currentUser(ctx)
	if !ok {
		unauthorized(ctx, "Authentication is required")
		return
	}

	var transaction domain.Transaction
	err := s.db.Transaction(func(tx *gorm.DB) error {
		account, err := s.lockedAuthorizedAccount(tx, request.AccountID, user)
		if err != nil {
			return err
		}

		amount, err := validateAmount(request.Amount)
		if err != nil {
			return err
		}
		currency, err := normalizeAccountCurrency(request.Currency, account)
		if err != nil {
			return err
		}
		if account.Balance.Cmp(amount) < 0 {
			return appBadRequest("Insufficient funds")
		}

		account.Balance = account.Balance.Sub(amount)
		account.Version++
		if err := tx.Save(&account).Error; err != nil {
			return err
		}

		transaction, err = s.saveTransaction(tx, account, domain.TransactionTypeWithdrawal, domain.TransactionDirectionDebit, amount, currency, request.Description)
		if err != nil {
			return err
		}
		if err := s.auditMoneyMovement(tx, user.ID, "TRANSACTION_WITHDRAWAL", transaction); err != nil {
			return err
		}
		return s.reviewFraudIfRequired(tx, transaction)
	})
	if handleError(ctx, err) {
		return
	}

	ctx.JSON(http.StatusOK, toTransactionResponse(transaction))
}

func (s *Server) getTransaction(ctx *gin.Context) {
	id, ok := parseUintParam(ctx, "id")
	if !ok {
		return
	}
	user, ok := currentUser(ctx)
	if !ok {
		unauthorized(ctx, "Authentication is required")
		return
	}

	var transaction domain.Transaction
	if err := s.db.Preload("Account").First(&transaction, id).Error; err != nil {
		notFound(ctx, "Transaction not found")
		return
	}
	if err := authorizeAccount(transaction.Account, user); err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, toTransactionResponse(transaction))
}

func (s *Server) listTransactions(ctx *gin.Context) {
	user, ok := currentUser(ctx)
	if !ok {
		unauthorized(ctx, "Authentication is required")
		return
	}
	page, size := parsePagination(ctx)

	query := s.db.Model(&domain.Transaction{})
	if accountIDRaw := ctx.Query("accountId"); accountIDRaw != "" {
		accountID, err := strconv.ParseUint(accountIDRaw, 10, 64)
		if err != nil {
			badRequest(ctx, "Invalid accountId")
			return
		}
		var account domain.Account
		if err := s.db.First(&account, accountID).Error; err != nil {
			notFound(ctx, "Account not found")
			return
		}
		if err := authorizeAccount(account, user); err != nil {
			handleError(ctx, err)
			return
		}
		query = query.Where("account_id = ?", accountID)
	} else if user.Role != domain.RoleAdmin {
		query = query.Joins("JOIN accounts ON accounts.id = transactions.account_id").
			Where("accounts.user_id = ?", user.ID)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		respondError(ctx, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	var transactions []domain.Transaction
	if err := query.Order("transactions.created_at DESC").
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

func (s *Server) lockedAuthorizedAccount(tx *gorm.DB, accountID uint64, user domain.User) (domain.Account, error) {
	if accountID == 0 {
		return domain.Account{}, appBadRequest("Account id is required")
	}

	var account domain.Account
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&account, accountID).Error; err != nil {
		return domain.Account{}, appNotFound("Account not found")
	}
	if err := authorizeAccount(account, user); err != nil {
		return domain.Account{}, err
	}
	if account.Status != domain.AccountStatusActive {
		return domain.Account{}, appBadRequest("Account is not active")
	}
	return account, nil
}

func authorizeAccount(account domain.Account, user domain.User) error {
	if account.UserID != user.ID && user.Role != domain.RoleAdmin {
		return appForbidden("You can only access your own account transactions")
	}
	return nil
}

func validateAmount(amount decimal.Decimal) (decimal.Decimal, error) {
	if amount.Cmp(decimal.Zero) <= 0 {
		return decimal.Zero, appBadRequest("Amount must be greater than zero")
	}
	return amount, nil
}

func normalizeAccountCurrency(currency string, account domain.Account) (string, error) {
	if strings.TrimSpace(currency) == "" {
		return account.Currency, nil
	}
	normalized := strings.ToUpper(strings.TrimSpace(currency))
	if normalized != account.Currency {
		return "", appBadRequest("Currency must match the account currency")
	}
	return normalized, nil
}

func (s *Server) saveTransaction(
	tx *gorm.DB,
	account domain.Account,
	transactionType string,
	direction string,
	amount decimal.Decimal,
	currency string,
	description string,
) (domain.Transaction, error) {
	transaction := domain.Transaction{
		AccountID:   account.ID,
		Type:        transactionType,
		Direction:   direction,
		Amount:      amount,
		Currency:    currency,
		Status:      domain.TransactionStatusSuccess,
		Reference:   uuid.New(),
		Description: description,
	}
	if err := tx.Create(&transaction).Error; err != nil {
		return domain.Transaction{}, err
	}
	return transaction, nil
}

func (s *Server) auditMoneyMovement(tx *gorm.DB, userID uint64, action string, transaction domain.Transaction) error {
	entityID := transaction.ID
	log := domain.AuditLog{
		UserID:     &userID,
		Action:     action,
		EntityType: "TRANSACTION",
		EntityID:   &entityID,
		Metadata: domain.JSONMap{
			"accountId": transaction.AccountID,
			"amount":    transaction.Amount.StringFixed(4),
			"currency":  transaction.Currency,
			"reference": transaction.Reference.String(),
			"direction": transaction.Direction,
			"type":      transaction.Type,
		},
	}
	return tx.Create(&log).Error
}

func (s *Server) reviewFraudIfRequired(tx *gorm.DB, transaction domain.Transaction) error {
	threshold, err := decimal.NewFromString(s.config.FraudThreshold)
	if err != nil {
		threshold = decimal.NewFromInt(10000)
	}
	if transaction.Amount.Cmp(threshold) <= 0 {
		return nil
	}

	riskScore := transaction.Amount.DivRound(threshold, 2).Mul(decimal.NewFromInt(10))
	maxScore := decimal.NewFromInt(99)
	if riskScore.Cmp(maxScore) > 0 {
		riskScore = maxScore
	}

	decision := domain.FraudDecisionReview
	if transaction.Amount.Cmp(threshold.Mul(decimal.NewFromInt(10))) >= 0 {
		decision = domain.FraudDecisionRejected
	}

	fraudCheck := domain.FraudCheck{
		TransactionID: transaction.ID,
		RiskScore:     riskScore,
		Decision:      decision,
	}
	return tx.Create(&fraudCheck).Error
}
