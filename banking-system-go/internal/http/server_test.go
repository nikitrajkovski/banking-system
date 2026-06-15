package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"banking-system-go/internal/config"
	"banking-system-go/internal/domain"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const testPassword = "password123"

type testApp struct {
	t      *testing.T
	db     *gorm.DB
	server *Server
}

func newTestApp(t *testing.T) *testApp {
	t.Helper()
	gin.SetMode(gin.TestMode)

	databaseName := strings.NewReplacer("/", "_", " ", "_").Replace(t.Name())
	db, err := gorm.Open(sqlite.Open("file:"+databaseName+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	if err := db.AutoMigrate(
		&domain.User{},
		&domain.Account{},
		&domain.Transaction{},
		&domain.Transfer{},
		&domain.Merchant{},
		&domain.Purchase{},
		&domain.FraudCheck{},
		&domain.AuditLog{},
	); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}

	seedTestData(t, db)

	server := NewServer(config.Config{
		Port:           "0",
		JWTSecret:      "404E635266556A586E3272357538782F413F4428472B4B6250645367566B5970",
		FraudThreshold: "10000",
		AutoMigrate:    false,
	}, db)

	return &testApp{t: t, db: db, server: server}
}

func seedTestData(t *testing.T, db *gorm.DB) {
	t.Helper()

	hash, err := bcrypt.GenerateFromPassword([]byte(testPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	users := []domain.User{
		{ID: 1, FirstName: "Admin", LastName: "User", Email: "admin@example.com", PasswordHash: string(hash), Role: domain.RoleAdmin, Status: domain.UserStatusActive},
		{ID: 2, FirstName: "Customer", LastName: "One", Email: "customer@example.com", PasswordHash: string(hash), Role: domain.RoleCustomer, Status: domain.UserStatusActive},
		{ID: 3, FirstName: "Customer", LastName: "Two", Email: "customer2@example.com", PasswordHash: string(hash), Role: domain.RoleCustomer, Status: domain.UserStatusActive},
	}
	if err := db.Create(&users).Error; err != nil {
		t.Fatalf("seed users: %v", err)
	}

	accounts := []domain.Account{
		{ID: 1, UserID: 2, AccountNumber: "ACCTEST000000001", AccountType: domain.AccountTypeChecking, Balance: decimal.NewFromInt(25000), Currency: "MKD", Status: domain.AccountStatusActive},
		{ID: 2, UserID: 3, AccountNumber: "ACCTEST000000002", AccountType: domain.AccountTypeChecking, Balance: decimal.NewFromInt(15000), Currency: "MKD", Status: domain.AccountStatusActive},
		{ID: 3, UserID: 2, AccountNumber: "ACCTEST000000003", AccountType: domain.AccountTypeSavings, Balance: decimal.NewFromInt(50000), Currency: "MKD", Status: domain.AccountStatusActive},
	}
	if err := db.Create(&accounts).Error; err != nil {
		t.Fatalf("seed accounts: %v", err)
	}

	merchants := []domain.Merchant{
		{ID: 1, Name: "Market One", Category: "GROCERY", Status: domain.MerchantStatusActive},
		{ID: 2, Name: "Blocked Shop", Category: "RETAIL", Status: "INACTIVE"},
	}
	if err := db.Create(&merchants).Error; err != nil {
		t.Fatalf("seed merchants: %v", err)
	}
}

func (app *testApp) login(email string) string {
	app.t.Helper()

	response := app.request(http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"email":    email,
		"password": testPassword,
	})
	assertStatus(app.t, http.StatusOK, response)

	token := strings.TrimSpace(response.Body.String())
	if strings.Count(token, ".") != 2 {
		app.t.Fatalf("expected jwt token, got %q", token)
	}
	return token
}

func (app *testApp) request(method, path, token string, body any) *httptest.ResponseRecorder {
	app.t.Helper()

	var requestBody *bytes.Reader
	if body == nil {
		requestBody = bytes.NewReader(nil)
	} else {
		payload, err := json.Marshal(body)
		if err != nil {
			app.t.Fatalf("marshal request body: %v", err)
		}
		requestBody = bytes.NewReader(payload)
	}

	request := httptest.NewRequest(method, path, requestBody)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}

	response := httptest.NewRecorder()
	app.server.Router().ServeHTTP(response, request)
	return response
}

func decodeBody[T any](t *testing.T, response *httptest.ResponseRecorder) T {
	t.Helper()

	var value T
	if err := json.Unmarshal(response.Body.Bytes(), &value); err != nil {
		t.Fatalf("decode response body %q: %v", response.Body.String(), err)
	}
	return value
}

func assertStatus(t *testing.T, expected int, response *httptest.ResponseRecorder) {
	t.Helper()
	if response.Code != expected {
		t.Fatalf("expected status %d, got %d with body %s", expected, response.Code, response.Body.String())
	}
}

func assertDecimal(t *testing.T, expected string, actual decimal.Decimal) {
	t.Helper()
	want := decimal.RequireFromString(expected)
	if !actual.Equal(want) {
		t.Fatalf("expected decimal %s, got %s", want, actual)
	}
}

func TestAuthenticationAndAuthorization(t *testing.T) {
	app := newTestApp(t)
	customerToken := app.login("customer@example.com")
	adminToken := app.login("admin@example.com")

	health := app.request(http.MethodGet, "/health", "", nil)
	assertStatus(t, http.StatusOK, health)

	metrics := app.request(http.MethodGet, "/metrics", "", nil)
	assertStatus(t, http.StatusOK, metrics)
	if !strings.Contains(metrics.Body.String(), "banking_go_http_requests_total") {
		t.Fatalf("expected banking metrics in /metrics response, got %q", metrics.Body.String())
	}

	missingToken := app.request(http.MethodGet, "/api/v1/auth/me", "", nil)
	assertStatus(t, http.StatusUnauthorized, missingToken)

	meResponse := app.request(http.MethodGet, "/api/v1/auth/me", customerToken, nil)
	assertStatus(t, http.StatusOK, meResponse)
	me := decodeBody[userResponse](t, meResponse)
	if me.Email != "customer@example.com" || me.Role != domain.RoleCustomer {
		t.Fatalf("unexpected current user response: %+v", me)
	}

	forbiddenProfile := app.request(http.MethodGet, "/api/v1/users/1", customerToken, nil)
	assertStatus(t, http.StatusForbidden, forbiddenProfile)

	forbiddenMerchant := app.request(http.MethodPost, "/api/v1/merchants", customerToken, map[string]any{
		"name":     "Customer Merchant",
		"category": "TEST",
	})
	assertStatus(t, http.StatusForbidden, forbiddenMerchant)

	blockResponse := app.request(http.MethodPatch, "/api/v1/users/3/status", adminToken, map[string]any{
		"status": domain.UserStatusBlocked,
	})
	assertStatus(t, http.StatusOK, blockResponse)

	blockedLogin := app.request(http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"email":    "customer2@example.com",
		"password": testPassword,
	})
	assertStatus(t, http.StatusForbidden, blockedLogin)
}

func TestMoneyMovementFlow(t *testing.T) {
	app := newTestApp(t)
	token := app.login("customer@example.com")

	balanceResp := app.request(http.MethodGet, "/api/v1/accounts/1/balance", token, nil)
	assertStatus(t, http.StatusOK, balanceResp)
	startingBalance := decodeBody[balanceResponse](t, balanceResp)
	assertDecimal(t, "25000", startingBalance.Balance)

	depositResponse := app.request(http.MethodPost, "/api/v1/transactions/deposit", token, map[string]any{
		"accountId":   1,
		"amount":      "100.00",
		"currency":    "MKD",
		"description": "Test deposit",
	})
	assertStatus(t, http.StatusOK, depositResponse)
	deposit := decodeBody[transactionResponse](t, depositResponse)
	if deposit.Type != domain.TransactionTypeDeposit || deposit.Direction != domain.TransactionDirectionCredit {
		t.Fatalf("unexpected deposit response: %+v", deposit)
	}

	withdrawResponse := app.request(http.MethodPost, "/api/v1/transactions/withdraw", token, map[string]any{
		"accountId":   1,
		"amount":      "40.00",
		"currency":    "MKD",
		"description": "Test withdrawal",
	})
	assertStatus(t, http.StatusOK, withdrawResponse)

	transferResp := app.request(http.MethodPost, "/api/v1/transfers", token, map[string]any{
		"fromAccountId": 1,
		"toAccountId":   2,
		"amount":        "25.00",
		"currency":      "MKD",
		"description":   "Test transfer",
	})
	assertStatus(t, http.StatusOK, transferResp)
	transfer := decodeBody[transferResponse](t, transferResp)
	if transfer.FromAccountID != 1 || transfer.ToAccountID != 2 || transfer.Status != domain.TransactionStatusSuccess {
		t.Fatalf("unexpected transfer response: %+v", transfer)
	}

	purchaseResp := app.request(http.MethodPost, "/api/v1/purchases", token, map[string]any{
		"accountId":   1,
		"merchantId":  1,
		"amount":      "35.00",
		"currency":    "MKD",
		"description": "Test purchase",
	})
	assertStatus(t, http.StatusOK, purchaseResp)
	purchase := decodeBody[purchaseResponse](t, purchaseResp)
	if purchase.AccountID != 1 || purchase.MerchantID != 1 || purchase.Status != domain.TransactionStatusSuccess {
		t.Fatalf("unexpected purchase response: %+v", purchase)
	}

	finalBalanceResp := app.request(http.MethodGet, "/api/v1/accounts/1/balance", token, nil)
	assertStatus(t, http.StatusOK, finalBalanceResp)
	finalBalance := decodeBody[balanceResponse](t, finalBalanceResp)
	assertDecimal(t, "25000", finalBalance.Balance)

	var transactionCount int64
	app.db.Model(&domain.Transaction{}).Count(&transactionCount)
	if transactionCount != 5 {
		t.Fatalf("expected 5 ledger transactions, got %d", transactionCount)
	}

	var auditLogCount int64
	app.db.Model(&domain.AuditLog{}).Count(&auditLogCount)
	if auditLogCount != 4 {
		t.Fatalf("expected 4 audit logs, got %d", auditLogCount)
	}
}

func TestValidationFailuresDoNotMutateBalances(t *testing.T) {
	app := newTestApp(t)
	customerToken := app.login("customer@example.com")
	adminToken := app.login("admin@example.com")

	cases := []struct {
		name   string
		method string
		path   string
		token  string
		body   map[string]any
		status int
	}{
		{
			name:   "withdraw insufficient funds",
			method: http.MethodPost,
			path:   "/api/v1/transactions/withdraw",
			token:  customerToken,
			body: map[string]any{
				"accountId": 1,
				"amount":    "999999.00",
				"currency":  "MKD",
			},
			status: http.StatusBadRequest,
		},
		{
			name:   "deposit currency mismatch",
			method: http.MethodPost,
			path:   "/api/v1/transactions/deposit",
			token:  customerToken,
			body: map[string]any{
				"accountId": 1,
				"amount":    "10.00",
				"currency":  "EUR",
			},
			status: http.StatusBadRequest,
		},
		{
			name:   "transfer from another customer account",
			method: http.MethodPost,
			path:   "/api/v1/transfers",
			token:  customerToken,
			body: map[string]any{
				"fromAccountId": 2,
				"toAccountId":   1,
				"amount":        "10.00",
				"currency":      "MKD",
			},
			status: http.StatusForbidden,
		},
		{
			name:   "purchase inactive merchant",
			method: http.MethodPost,
			path:   "/api/v1/purchases",
			token:  customerToken,
			body: map[string]any{
				"accountId":  1,
				"merchantId": 2,
				"amount":     "10.00",
				"currency":   "MKD",
			},
			status: http.StatusBadRequest,
		},
		{
			name:   "read another customer account",
			method: http.MethodGet,
			path:   "/api/v1/accounts/2",
			token:  customerToken,
			status: http.StatusForbidden,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			response := app.request(tc.method, tc.path, tc.token, tc.body)
			assertStatus(t, tc.status, response)
		})
	}

	freezeResponse := app.request(http.MethodPatch, "/api/v1/admin/accounts/1/freeze", adminToken, nil)
	assertStatus(t, http.StatusOK, freezeResponse)

	frozenDeposit := app.request(http.MethodPost, "/api/v1/transactions/deposit", customerToken, map[string]any{
		"accountId": 1,
		"amount":    "10.00",
		"currency":  "MKD",
	})
	assertStatus(t, http.StatusBadRequest, frozenDeposit)

	var account domain.Account
	if err := app.db.First(&account, 1).Error; err != nil {
		t.Fatalf("load account: %v", err)
	}
	assertDecimal(t, "25000", account.Balance)
}

func TestAdminStatsAuditAndFraudQueries(t *testing.T) {
	app := newTestApp(t)
	customerToken := app.login("customer@example.com")
	adminToken := app.login("admin@example.com")

	fraudDeposit := app.request(http.MethodPost, "/api/v1/transactions/deposit", customerToken, map[string]any{
		"accountId":   1,
		"amount":      "10001.00",
		"currency":    "MKD",
		"description": "Fraud threshold test",
	})
	assertStatus(t, http.StatusOK, fraudDeposit)

	customerAudit := app.request(http.MethodGet, "/api/v1/audit-logs", customerToken, nil)
	assertStatus(t, http.StatusForbidden, customerAudit)

	statsResponse := app.request(http.MethodGet, "/api/v1/admin/stats", adminToken, nil)
	assertStatus(t, http.StatusOK, statsResponse)
	var stats map[string]int64
	if err := json.Unmarshal(statsResponse.Body.Bytes(), &stats); err != nil {
		t.Fatalf("decode stats: %v", err)
	}
	expectedStats := map[string]int64{
		"users":        3,
		"accounts":     3,
		"transactions": 1,
		"fraudChecks":  1,
		"auditLogs":    1,
	}
	for key, expected := range expectedStats {
		if stats[key] != expected {
			t.Fatalf("expected %s=%d, got %d from %+v", key, expected, stats[key], stats)
		}
	}

	auditResponse := app.request(http.MethodGet, "/api/v1/audit-logs?size=1", adminToken, nil)
	assertStatus(t, http.StatusOK, auditResponse)
	var auditPage pageResponse[auditLogResponse]
	if err := json.Unmarshal(auditResponse.Body.Bytes(), &auditPage); err != nil {
		t.Fatalf("decode audit page: %v", err)
	}
	if auditPage.TotalElements != 1 || len(auditPage.Content) != 1 {
		t.Fatalf("unexpected audit page: %+v", auditPage)
	}

	fraudResponse := app.request(http.MethodGet, "/api/v1/fraud-checks?decision=REVIEW", adminToken, nil)
	assertStatus(t, http.StatusOK, fraudResponse)
	var fraudPage pageResponse[fraudCheckResponse]
	if err := json.Unmarshal(fraudResponse.Body.Bytes(), &fraudPage); err != nil {
		t.Fatalf("decode fraud page: %v", err)
	}
	if fraudPage.TotalElements != 1 || len(fraudPage.Content) != 1 {
		t.Fatalf("unexpected fraud page: %+v", fraudPage)
	}
	if fraudPage.Content[0].Decision != domain.FraudDecisionReview {
		t.Fatalf("expected REVIEW fraud decision, got %+v", fraudPage.Content[0])
	}
}

func TestOpenAccountAndRegister(t *testing.T) {
	app := newTestApp(t)

	registerResponse := app.request(http.MethodPost, "/api/v1/auth/register", "", map[string]any{
		"firstName": "New",
		"lastName":  "Customer",
		"email":     "new.customer@example.com",
		"password":  testPassword,
	})
	assertStatus(t, http.StatusOK, registerResponse)
	newCustomerToken := strings.TrimSpace(registerResponse.Body.String())

	openAccountResponse := app.request(http.MethodPost, "/api/v1/accounts", newCustomerToken, map[string]any{
		"accountType": domain.AccountTypeSavings,
		"currency":    "eur",
	})
	assertStatus(t, http.StatusOK, openAccountResponse)
	account := decodeBody[accountResponse](t, openAccountResponse)
	if account.AccountType != domain.AccountTypeSavings || account.Currency != "EUR" || account.Status != domain.AccountStatusActive {
		t.Fatalf("unexpected opened account: %+v", account)
	}

	duplicateResponse := app.request(http.MethodPost, "/api/v1/auth/register", "", map[string]any{
		"firstName": "New",
		"lastName":  "Customer",
		"email":     "new.customer@example.com",
		"password":  testPassword,
	})
	assertStatus(t, http.StatusConflict, duplicateResponse)
}
