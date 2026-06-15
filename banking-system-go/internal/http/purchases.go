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
)

type purchaseRequest struct {
	AccountID   uint64          `json:"accountId"`
	MerchantID  uint64          `json:"merchantId"`
	Amount      decimal.Decimal `json:"amount"`
	Currency    string          `json:"currency"`
	Description string          `json:"description"`
}

type purchaseResponse struct {
	ID         uint64          `json:"id"`
	AccountID  uint64          `json:"accountId"`
	MerchantID uint64          `json:"merchantId"`
	Amount     decimal.Decimal `json:"amount"`
	Currency   string          `json:"currency"`
	Status     string          `json:"status"`
	Reference  uuid.UUID       `json:"reference"`
	CreatedAt  time.Time       `json:"createdAt"`
}

func (s *Server) purchase(ctx *gin.Context) {
	var request purchaseRequest
	if abortIfBindError(ctx, ctx.ShouldBindJSON(&request)) {
		return
	}
	user, ok := currentUser(ctx)
	if !ok {
		unauthorized(ctx, "Authentication is required")
		return
	}

	var purchase domain.Purchase
	err := s.db.Transaction(func(tx *gorm.DB) error {
		account, err := s.lockedAuthorizedAccount(tx, request.AccountID, user)
		if err != nil {
			return err
		}
		merchant, err := s.activeMerchant(tx, request.MerchantID)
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

		purchase = domain.Purchase{
			AccountID:  account.ID,
			MerchantID: merchant.ID,
			Amount:     amount,
			Currency:   currency,
			Status:     domain.TransactionStatusSuccess,
			Reference:  uuid.New(),
		}
		if err := tx.Create(&purchase).Error; err != nil {
			return err
		}

		transaction, err := s.saveTransaction(tx, account, domain.TransactionTypePurchase, domain.TransactionDirectionDebit, amount, currency, request.Description)
		if err != nil {
			return err
		}
		if err := s.auditPurchase(tx, user.ID, purchase, transaction); err != nil {
			return err
		}
		return s.reviewFraudIfRequired(tx, transaction)
	})
	if handleError(ctx, err) {
		return
	}

	ctx.JSON(http.StatusOK, toPurchaseResponse(purchase))
}

func (s *Server) activeMerchant(tx *gorm.DB, merchantID uint64) (domain.Merchant, error) {
	if merchantID == 0 {
		return domain.Merchant{}, appBadRequest("Merchant id is required")
	}

	var merchant domain.Merchant
	if err := tx.First(&merchant, merchantID).Error; err != nil {
		return domain.Merchant{}, appNotFound("Merchant not found")
	}
	if !strings.EqualFold(merchant.Status, domain.MerchantStatusActive) {
		return domain.Merchant{}, appBadRequest("Merchant is not active")
	}
	return merchant, nil
}

func (s *Server) auditPurchase(tx *gorm.DB, userID uint64, purchase domain.Purchase, transaction domain.Transaction) error {
	entityID := purchase.ID
	log := domain.AuditLog{
		UserID:     &userID,
		Action:     "PURCHASE_CREATE",
		EntityType: "PURCHASE",
		EntityID:   &entityID,
		Metadata: domain.JSONMap{
			"accountId":         purchase.AccountID,
			"merchantId":        purchase.MerchantID,
			"amount":            purchase.Amount.StringFixed(4),
			"currency":          purchase.Currency,
			"purchaseReference": purchase.Reference.String(),
			"transactionId":     transaction.ID,
		},
	}
	return tx.Create(&log).Error
}

func toPurchaseResponse(purchase domain.Purchase) purchaseResponse {
	return purchaseResponse{
		ID:         purchase.ID,
		AccountID:  purchase.AccountID,
		MerchantID: purchase.MerchantID,
		Amount:     purchase.Amount,
		Currency:   purchase.Currency,
		Status:     purchase.Status,
		Reference:  purchase.Reference,
		CreatedAt:  purchase.CreatedAt,
	}
}
