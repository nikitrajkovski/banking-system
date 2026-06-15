package api

import (
	"net/http"
	"strings"
	"time"

	"banking-system-go/internal/domain"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type transferRequest struct {
	FromAccountID uint64          `json:"fromAccountId"`
	ToAccountID   uint64          `json:"toAccountId"`
	Amount        decimal.Decimal `json:"amount"`
	Currency      string          `json:"currency"`
	Description   string          `json:"description"`
}

type transferResponse struct {
	ID            uint64          `json:"id"`
	FromAccountID uint64          `json:"fromAccountId"`
	ToAccountID   uint64          `json:"toAccountId"`
	Amount        decimal.Decimal `json:"amount"`
	Currency      string          `json:"currency"`
	Status        string          `json:"status"`
	Reference     uuid.UUID       `json:"reference"`
	CreatedAt     time.Time       `json:"createdAt"`
}

func (s *Server) transfer(ctx *gin.Context) {
	var request transferRequest
	if abortIfBindError(ctx, ctx.ShouldBindJSON(&request)) {
		return
	}
	user, ok := currentUser(ctx)
	if !ok {
		unauthorized(ctx, "Authentication is required")
		return
	}

	var transfer domain.Transfer
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if request.FromAccountID == 0 || request.ToAccountID == 0 {
			return appBadRequest("Both account ids are required")
		}
		if request.FromAccountID == request.ToAccountID {
			return appBadRequest("Cannot transfer to the same account")
		}

		amount, err := validateAmount(request.Amount)
		if err != nil {
			return err
		}

		fromAccount, toAccount, err := s.lockTransferAccounts(tx, request.FromAccountID, request.ToAccountID)
		if err != nil {
			return err
		}
		if fromAccount.UserID != user.ID && user.Role != domain.RoleAdmin {
			return appForbidden("You can only transfer from your own account")
		}
		if fromAccount.Status != domain.AccountStatusActive {
			return appBadRequest("Source account is not active")
		}
		if toAccount.Status != domain.AccountStatusActive {
			return appBadRequest("Target account is not active")
		}

		currency, err := normalizeTransferCurrency(request.Currency, fromAccount, toAccount)
		if err != nil {
			return err
		}
		if fromAccount.Balance.Cmp(amount) < 0 {
			return appBadRequest("Insufficient funds")
		}

		fromAccount.Balance = fromAccount.Balance.Sub(amount)
		fromAccount.Version++
		toAccount.Balance = toAccount.Balance.Add(amount)
		toAccount.Version++
		if err := tx.Save(&fromAccount).Error; err != nil {
			return err
		}
		if err := tx.Save(&toAccount).Error; err != nil {
			return err
		}

		debit, err := s.saveTransaction(tx, fromAccount, domain.TransactionTypeTransfer, domain.TransactionDirectionDebit, amount, currency, request.Description)
		if err != nil {
			return err
		}
		credit, err := s.saveTransaction(tx, toAccount, domain.TransactionTypeTransfer, domain.TransactionDirectionCredit, amount, currency, request.Description)
		if err != nil {
			return err
		}

		transfer = domain.Transfer{
			FromAccountID: fromAccount.ID,
			ToAccountID:   toAccount.ID,
			Amount:        amount,
			Currency:      currency,
			Status:        domain.TransactionStatusSuccess,
			Reference:     uuid.New(),
		}
		if err := tx.Create(&transfer).Error; err != nil {
			return err
		}
		if err := s.auditTransfer(tx, user.ID, transfer, debit, credit); err != nil {
			return err
		}
		return s.reviewFraudIfRequired(tx, debit)
	})
	if handleError(ctx, err) {
		return
	}

	ctx.JSON(http.StatusOK, toTransferResponse(transfer))
}

func (s *Server) lockTransferAccounts(tx *gorm.DB, fromAccountID uint64, toAccountID uint64) (domain.Account, domain.Account, error) {
	firstID, secondID := fromAccountID, toAccountID
	if firstID > secondID {
		firstID, secondID = secondID, firstID
	}

	var first domain.Account
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&first, firstID).Error; err != nil {
		return domain.Account{}, domain.Account{}, appNotFound("Account not found")
	}
	var second domain.Account
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&second, secondID).Error; err != nil {
		return domain.Account{}, domain.Account{}, appNotFound("Account not found")
	}

	if first.ID == fromAccountID {
		return first, second, nil
	}
	return second, first, nil
}

func normalizeTransferCurrency(currency string, fromAccount domain.Account, toAccount domain.Account) (string, error) {
	normalized := strings.TrimSpace(strings.ToUpper(currency))
	if normalized == "" {
		normalized = fromAccount.Currency
	}

	if normalized != fromAccount.Currency || normalized != toAccount.Currency {
		return "", appBadRequest("Currency must match both account currencies")
	}
	return normalized, nil
}

func (s *Server) auditTransfer(tx *gorm.DB, userID uint64, transfer domain.Transfer, debit domain.Transaction, credit domain.Transaction) error {
	entityID := transfer.ID
	log := domain.AuditLog{
		UserID:     &userID,
		Action:     "TRANSFER_CREATE",
		EntityType: "TRANSFER",
		EntityID:   &entityID,
		Metadata: domain.JSONMap{
			"fromAccountId":       transfer.FromAccountID,
			"toAccountId":         transfer.ToAccountID,
			"amount":              transfer.Amount.StringFixed(4),
			"currency":            transfer.Currency,
			"transferReference":   transfer.Reference.String(),
			"debitTransactionId":  debit.ID,
			"creditTransactionId": credit.ID,
		},
	}
	return tx.Create(&log).Error
}

func toTransferResponse(transfer domain.Transfer) transferResponse {
	return transferResponse{
		ID:            transfer.ID,
		FromAccountID: transfer.FromAccountID,
		ToAccountID:   transfer.ToAccountID,
		Amount:        transfer.Amount,
		Currency:      transfer.Currency,
		Status:        transfer.Status,
		Reference:     transfer.Reference,
		CreatedAt:     transfer.CreatedAt,
	}
}
