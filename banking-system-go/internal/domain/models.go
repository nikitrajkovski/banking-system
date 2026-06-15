package domain

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

const (
	RoleCustomer = "CUSTOMER"
	RoleAdmin    = "ADMIN"

	UserStatusActive  = "ACTIVE"
	UserStatusBlocked = "BLOCKED"

	AccountTypeChecking = "CHECKING"
	AccountTypeSavings  = "SAVINGS"

	AccountStatusActive = "ACTIVE"
	AccountStatusFrozen = "FROZEN"
	AccountStatusClosed = "CLOSED"

	TransactionTypeDeposit    = "DEPOSIT"
	TransactionTypeWithdrawal = "WITHDRAWAL"
	TransactionTypeTransfer   = "TRANSFER"
	TransactionTypePurchase   = "PURCHASE"

	TransactionDirectionCredit = "CREDIT"
	TransactionDirectionDebit  = "DEBIT"

	TransactionStatusPending = "PENDING"
	TransactionStatusSuccess = "SUCCESS"
	TransactionStatusFailed  = "FAILED"

	FraudDecisionApproved = "APPROVED"
	FraudDecisionReview   = "REVIEW"
	FraudDecisionRejected = "REJECTED"

	MerchantStatusActive = "ACTIVE"
)

type User struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	FirstName    string    `gorm:"column:first_name;size:100;not null" json:"firstName"`
	LastName     string    `gorm:"column:last_name;size:100;not null" json:"lastName"`
	Email        string    `gorm:"size:255;uniqueIndex;not null" json:"email"`
	PasswordHash string    `gorm:"column:password_hash;type:text;not null" json:"-"`
	Role         string    `gorm:"size:20;not null" json:"role"`
	Status       string    `gorm:"size:20;not null;default:ACTIVE" json:"status"`
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt    time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
}

type Account struct {
	ID            uint64          `gorm:"primaryKey" json:"id"`
	UserID        uint64          `gorm:"column:user_id;not null;index" json:"userId"`
	User          User            `gorm:"foreignKey:UserID" json:"-"`
	AccountNumber string          `gorm:"column:account_number;size:34;uniqueIndex;not null" json:"accountNumber"`
	AccountType   string          `gorm:"column:account_type;size:20;not null" json:"accountType"`
	Balance       decimal.Decimal `gorm:"type:numeric(19,4);not null;default:0" json:"balance"`
	Currency      string          `gorm:"size:3;not null;default:MKD" json:"currency"`
	Status        string          `gorm:"size:20;not null;default:ACTIVE" json:"status"`
	Version       uint64          `gorm:"not null;default:0" json:"version"`
	CreatedAt     time.Time       `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt     time.Time       `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
}

type Transaction struct {
	ID          uint64          `gorm:"primaryKey" json:"id"`
	AccountID   uint64          `gorm:"column:account_id;not null;index" json:"accountId"`
	Account     Account         `gorm:"foreignKey:AccountID" json:"-"`
	Type        string          `gorm:"size:20;not null" json:"type"`
	Direction   string          `gorm:"size:10;not null" json:"direction"`
	Amount      decimal.Decimal `gorm:"type:numeric(19,4);not null" json:"amount"`
	Currency    string          `gorm:"size:3;not null" json:"currency"`
	Status      string          `gorm:"size:20;not null;default:SUCCESS" json:"status"`
	Reference   uuid.UUID       `gorm:"type:uuid;uniqueIndex;not null" json:"reference"`
	Description string          `gorm:"type:text" json:"description"`
	CreatedAt   time.Time       `gorm:"column:created_at;autoCreateTime;index" json:"createdAt"`
}

type Transfer struct {
	ID            uint64          `gorm:"primaryKey" json:"id"`
	FromAccountID uint64          `gorm:"column:from_account_id;not null;index" json:"fromAccountId"`
	FromAccount   Account         `gorm:"foreignKey:FromAccountID" json:"-"`
	ToAccountID   uint64          `gorm:"column:to_account_id;not null;index" json:"toAccountId"`
	ToAccount     Account         `gorm:"foreignKey:ToAccountID" json:"-"`
	Amount        decimal.Decimal `gorm:"type:numeric(19,4);not null" json:"amount"`
	Currency      string          `gorm:"size:3;not null" json:"currency"`
	Status        string          `gorm:"size:20;not null" json:"status"`
	Reference     uuid.UUID       `gorm:"type:uuid;uniqueIndex;not null" json:"reference"`
	CreatedAt     time.Time       `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
}

type Merchant struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:255;not null" json:"name"`
	Category  string    `gorm:"size:100" json:"category"`
	Status    string    `gorm:"size:20;not null;default:ACTIVE" json:"status"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
}

type Purchase struct {
	ID         uint64          `gorm:"primaryKey" json:"id"`
	AccountID  uint64          `gorm:"column:account_id;not null;index" json:"accountId"`
	Account    Account         `gorm:"foreignKey:AccountID" json:"-"`
	MerchantID uint64          `gorm:"column:merchant_id;not null" json:"merchantId"`
	Merchant   Merchant        `gorm:"foreignKey:MerchantID" json:"-"`
	Amount     decimal.Decimal `gorm:"type:numeric(19,4);not null" json:"amount"`
	Currency   string          `gorm:"size:3;not null" json:"currency"`
	Status     string          `gorm:"size:20;not null" json:"status"`
	Reference  uuid.UUID       `gorm:"type:uuid;uniqueIndex;not null" json:"reference"`
	CreatedAt  time.Time       `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
}

type FraudCheck struct {
	ID            uint64          `gorm:"primaryKey" json:"id"`
	TransactionID uint64          `gorm:"column:transaction_id;not null" json:"transactionId"`
	Transaction   Transaction     `gorm:"foreignKey:TransactionID" json:"-"`
	RiskScore     decimal.Decimal `gorm:"column:risk_score;type:numeric(5,2);not null" json:"riskScore"`
	Decision      string          `gorm:"size:20;not null" json:"decision"`
	CreatedAt     time.Time       `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
}

type AuditLog struct {
	ID         uint64    `gorm:"primaryKey" json:"id"`
	UserID     *uint64   `gorm:"column:user_id;index" json:"userId"`
	Action     string    `gorm:"size:100;not null" json:"action"`
	EntityType string    `gorm:"column:entity_type;size:50;not null" json:"entityType"`
	EntityID   *uint64   `gorm:"column:entity_id" json:"entityId"`
	Metadata   JSONMap   `gorm:"type:jsonb" json:"metadata"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime;index" json:"createdAt"`
}

type JSONMap map[string]any

func (m JSONMap) Value() (driver.Value, error) {
	if m == nil {
		return []byte("{}"), nil
	}
	return json.Marshal(m)
}

func (m *JSONMap) Scan(value any) error {
	if value == nil {
		*m = JSONMap{}
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		if text, ok := value.(string); ok {
			bytes = []byte(text)
		}
	}

	return json.Unmarshal(bytes, m)
}
