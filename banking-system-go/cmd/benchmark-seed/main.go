package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"banking-system-go/internal/domain"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	defaultPassword = "password123"
	defaultCurrency = "MKD"
)

type seedConfig struct {
	dsn                string
	benchmarkUsers     int
	accountsPerUser    int
	merchantCount      int
	transactionCount   int
	batchSize          int
	reset              bool
	password           string
	fraudThreshold     decimal.Decimal
	benchmarkStartedAt time.Time
}

type seedData struct {
	users        []domain.User
	accounts     []domain.Account
	merchants    []domain.Merchant
	transactions []domain.Transaction
	transfers    []domain.Transfer
	purchases    []domain.Purchase
	fraudChecks  []domain.FraudCheck
	auditLogs    []domain.AuditLog
}

func main() {
	cfg, err := parseConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	db, err := gorm.Open(postgres.Open(cfg.dsn), &gorm.Config{
		Logger:                 logger.Default.LogMode(logger.Silent),
		SkipDefaultTransaction: true,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect database: %v\n", err)
		os.Exit(1)
	}

	data, err := buildSeedData(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "build seed data: %v\n", err)
		os.Exit(1)
	}

	if err := writeSeedData(db, cfg, data); err != nil {
		fmt.Fprintf(os.Stderr, "write seed data: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf(
		"Seeded %d users, %d accounts, %d merchants, %d transactions, %d transfers, %d purchases, %d fraud checks, and %d audit logs.\n",
		len(data.users),
		len(data.accounts),
		len(data.merchants),
		len(data.transactions),
		len(data.transfers),
		len(data.purchases),
		len(data.fraudChecks),
		len(data.auditLogs),
	)
}

func parseConfig() (seedConfig, error) {
	var fraudThreshold string
	cfg := seedConfig{
		benchmarkStartedAt: time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC),
	}

	flag.StringVar(&cfg.dsn, "dsn", os.Getenv("DATABASE_DSN"), "PostgreSQL DSN. Falls back to DATABASE_DSN.")
	flag.IntVar(&cfg.benchmarkUsers, "users", 10000, "Number of generated benchmark customers. Three known seed users are always added.")
	flag.IntVar(&cfg.accountsPerUser, "accounts-per-user", 2, "Accounts created for each generated benchmark customer.")
	flag.IntVar(&cfg.merchantCount, "merchants", 100, "Total merchants to seed. Minimum is 3 because baseline merchants are always present.")
	flag.IntVar(&cfg.transactionCount, "transactions", 100000, "Total ledger transaction rows to seed.")
	flag.IntVar(&cfg.batchSize, "batch-size", 1000, "Insert batch size.")
	flag.BoolVar(&cfg.reset, "reset", false, "Truncate existing banking data before seeding.")
	flag.StringVar(&cfg.password, "password", defaultPassword, "Password assigned to all seeded users.")
	flag.StringVar(&fraudThreshold, "fraud-threshold", "10000", "Fraud review threshold.")
	flag.Parse()

	if cfg.dsn == "" {
		return cfg, errors.New("dsn is required; pass -dsn or set DATABASE_DSN")
	}
	if cfg.benchmarkUsers < 0 {
		return cfg, errors.New("users must be greater than or equal to zero")
	}
	if cfg.accountsPerUser < 1 {
		return cfg, errors.New("accounts-per-user must be greater than zero")
	}
	if cfg.merchantCount < 3 {
		return cfg, errors.New("merchants must be at least 3")
	}
	if cfg.transactionCount < 0 {
		return cfg, errors.New("transactions must be greater than or equal to zero")
	}
	if cfg.batchSize < 1 {
		return cfg, errors.New("batch-size must be greater than zero")
	}

	threshold, err := decimal.NewFromString(fraudThreshold)
	if err != nil {
		return cfg, fmt.Errorf("fraud-threshold must be a decimal: %w", err)
	}
	cfg.fraudThreshold = threshold

	return cfg, nil
}

func buildSeedData(cfg seedConfig) (seedData, error) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(cfg.password), bcrypt.DefaultCost)
	if err != nil {
		return seedData{}, err
	}

	data := seedData{}
	data.users = seedUsers(cfg, string(passwordHash))
	data.accounts = seedAccounts(cfg)
	data.merchants = seedMerchants(cfg)

	accountBalances := make(map[uint64]decimal.Decimal, len(data.accounts))
	accountIndexes := make(map[uint64]int, len(data.accounts))
	accountIDs := make([]uint64, 0, len(data.accounts))
	for index, account := range data.accounts {
		accountBalances[account.ID] = account.Balance
		accountIndexes[account.ID] = index
		accountIDs = append(accountIDs, account.ID)
	}

	activeMerchantIDs := make([]uint64, 0, len(data.merchants))
	for _, merchant := range data.merchants {
		if merchant.Status == domain.MerchantStatusActive {
			activeMerchantIDs = append(activeMerchantIDs, merchant.ID)
		}
	}

	generateLedger(cfg, &data, accountBalances, accountIDs, activeMerchantIDs)
	for accountID, balance := range accountBalances {
		data.accounts[accountIndexes[accountID]].Balance = balance
	}

	return data, nil
}

func seedUsers(cfg seedConfig, passwordHash string) []domain.User {
	users := []domain.User{
		knownUser(1, "Admin", "User", "admin@example.com", passwordHash, domain.RoleAdmin, cfg.benchmarkStartedAt),
		knownUser(2, "Customer", "One", "customer@example.com", passwordHash, domain.RoleCustomer, cfg.benchmarkStartedAt),
		knownUser(3, "Customer", "Two", "customer2@example.com", passwordHash, domain.RoleCustomer, cfg.benchmarkStartedAt),
	}

	for index := 1; index <= cfg.benchmarkUsers; index++ {
		id := uint64(index + 3)
		users = append(users, knownUser(
			id,
			fmt.Sprintf("Benchmark%05d", index),
			"Customer",
			fmt.Sprintf("bench%06d@example.com", index),
			passwordHash,
			domain.RoleCustomer,
			cfg.benchmarkStartedAt.Add(time.Duration(index)*time.Second),
		))
	}

	return users
}

func knownUser(id uint64, firstName string, lastName string, email string, passwordHash string, role string, createdAt time.Time) domain.User {
	return domain.User{
		ID:           id,
		FirstName:    firstName,
		LastName:     lastName,
		Email:        email,
		PasswordHash: passwordHash,
		Role:         role,
		Status:       domain.UserStatusActive,
		CreatedAt:    createdAt,
		UpdatedAt:    createdAt,
	}
}

func seedAccounts(cfg seedConfig) []domain.Account {
	accounts := []domain.Account{
		knownAccount(1, 2, "ACCBENCH0000000001", domain.AccountTypeChecking, "25000.0000", cfg.benchmarkStartedAt),
		knownAccount(2, 3, "ACCBENCH0000000002", domain.AccountTypeChecking, "15000.0000", cfg.benchmarkStartedAt),
		knownAccount(3, 2, "ACCBENCH0000000003", domain.AccountTypeSavings, "50000.0000", cfg.benchmarkStartedAt),
	}

	nextID := uint64(4)
	for userIndex := 1; userIndex <= cfg.benchmarkUsers; userIndex++ {
		userID := uint64(userIndex + 3)
		for accountIndex := 1; accountIndex <= cfg.accountsPerUser; accountIndex++ {
			accountType := domain.AccountTypeChecking
			if accountIndex%2 == 0 {
				accountType = domain.AccountTypeSavings
			}
			balance := decimal.NewFromInt(100000 + int64((userIndex+accountIndex)%1000)*10)
			accounts = append(accounts, domain.Account{
				ID:            nextID,
				UserID:        userID,
				AccountNumber: fmt.Sprintf("ACCBENCH%012d", nextID),
				AccountType:   accountType,
				Balance:       balance,
				Currency:      defaultCurrency,
				Status:        domain.AccountStatusActive,
				Version:       0,
				CreatedAt:     cfg.benchmarkStartedAt.Add(time.Duration(nextID) * time.Second),
				UpdatedAt:     cfg.benchmarkStartedAt.Add(time.Duration(nextID) * time.Second),
			})
			nextID++
		}
	}

	return accounts
}

func knownAccount(id uint64, userID uint64, accountNumber string, accountType string, balance string, createdAt time.Time) domain.Account {
	return domain.Account{
		ID:            id,
		UserID:        userID,
		AccountNumber: accountNumber,
		AccountType:   accountType,
		Balance:       decimal.RequireFromString(balance),
		Currency:      defaultCurrency,
		Status:        domain.AccountStatusActive,
		Version:       0,
		CreatedAt:     createdAt,
		UpdatedAt:     createdAt,
	}
}

func seedMerchants(cfg seedConfig) []domain.Merchant {
	merchants := []domain.Merchant{
		{ID: 1, Name: "Market One", Category: "GROCERY", Status: domain.MerchantStatusActive, CreatedAt: cfg.benchmarkStartedAt},
		{ID: 2, Name: "Fuel Station", Category: "FUEL", Status: domain.MerchantStatusActive, CreatedAt: cfg.benchmarkStartedAt},
		{ID: 3, Name: "Blocked Shop", Category: "RETAIL", Status: "INACTIVE", CreatedAt: cfg.benchmarkStartedAt},
	}

	categories := []string{"GROCERY", "FUEL", "RETAIL", "TRAVEL", "SERVICES", "ONLINE"}
	for id := 4; id <= cfg.merchantCount; id++ {
		merchants = append(merchants, domain.Merchant{
			ID:        uint64(id),
			Name:      fmt.Sprintf("Benchmark Merchant %03d", id),
			Category:  categories[id%len(categories)],
			Status:    domain.MerchantStatusActive,
			CreatedAt: cfg.benchmarkStartedAt.Add(time.Duration(id) * time.Minute),
		})
	}

	return merchants
}

func generateLedger(
	cfg seedConfig,
	data *seedData,
	accountBalances map[uint64]decimal.Decimal,
	accountIDs []uint64,
	activeMerchantIDs []uint64,
) {
	transactionID := uint64(1)
	transferID := uint64(1)
	purchaseID := uint64(1)
	fraudCheckID := uint64(1)
	auditLogID := uint64(1)

	addInitialTransaction := func(accountID uint64, amount string) {
		if int(transactionID) > cfg.transactionCount {
			return
		}
		transaction := domain.Transaction{
			ID:          transactionID,
			AccountID:   accountID,
			Type:        domain.TransactionTypeDeposit,
			Direction:   domain.TransactionDirectionCredit,
			Amount:      decimal.RequireFromString(amount),
			Currency:    defaultCurrency,
			Status:      domain.TransactionStatusSuccess,
			Reference:   deterministicUUID("transaction", transactionID),
			Description: "Initial benchmark deposit",
			CreatedAt:   cfg.benchmarkStartedAt.Add(-24 * time.Hour),
		}
		data.transactions = append(data.transactions, transaction)
		transactionID++
	}

	addInitialTransaction(1, "25000.0000")
	addInitialTransaction(2, "15000.0000")
	addInitialTransaction(3, "50000.0000")

	operation := 1
	for len(data.transactions) < cfg.transactionCount {
		createdAt := cfg.benchmarkStartedAt.Add(time.Duration(operation) * time.Minute)
		remaining := cfg.transactionCount - len(data.transactions)

		if operation%10 == 0 && operation%50 != 0 && remaining >= 2 && len(accountIDs) > 1 {
			fromAccountID := accountIDs[operation%len(accountIDs)]
			toAccountID := accountIDs[(operation*7+1)%len(accountIDs)]
			if fromAccountID == toAccountID {
				toAccountID = accountIDs[(operation+1)%len(accountIDs)]
			}
			amount := normalAmount(operation)
			if accountBalances[fromAccountID].Cmp(amount) < 0 {
				amount = decimal.NewFromInt(10)
			}
			accountBalances[fromAccountID] = accountBalances[fromAccountID].Sub(amount)
			accountBalances[toAccountID] = accountBalances[toAccountID].Add(amount)

			debit := newTransaction(transactionID, fromAccountID, domain.TransactionTypeTransfer, domain.TransactionDirectionDebit, amount, "Benchmark transfer debit", createdAt)
			transactionID++
			credit := newTransaction(transactionID, toAccountID, domain.TransactionTypeTransfer, domain.TransactionDirectionCredit, amount, "Benchmark transfer credit", createdAt)
			transactionID++
			transfer := domain.Transfer{
				ID:            transferID,
				FromAccountID: fromAccountID,
				ToAccountID:   toAccountID,
				Amount:        amount,
				Currency:      defaultCurrency,
				Status:        domain.TransactionStatusSuccess,
				Reference:     deterministicUUID("transfer", transferID),
				CreatedAt:     createdAt,
			}
			data.transactions = append(data.transactions, debit, credit)
			data.transfers = append(data.transfers, transfer)
			data.auditLogs = append(data.auditLogs, transferAuditLog(auditLogID, transfer, debit, credit, createdAt))
			transferID++
			auditLogID++
		} else if operation%3 == 0 && operation%50 != 0 && len(activeMerchantIDs) > 0 {
			accountID := accountIDs[(operation*5)%len(accountIDs)]
			merchantID := activeMerchantIDs[operation%len(activeMerchantIDs)]
			amount := normalAmount(operation)
			if accountBalances[accountID].Cmp(amount) < 0 {
				operation++
				continue
			}
			accountBalances[accountID] = accountBalances[accountID].Sub(amount)

			purchase := domain.Purchase{
				ID:         purchaseID,
				AccountID:  accountID,
				MerchantID: merchantID,
				Amount:     amount,
				Currency:   defaultCurrency,
				Status:     domain.TransactionStatusSuccess,
				Reference:  deterministicUUID("purchase", purchaseID),
				CreatedAt:  createdAt,
			}
			transaction := newTransaction(transactionID, accountID, domain.TransactionTypePurchase, domain.TransactionDirectionDebit, amount, "Benchmark purchase", createdAt)
			transactionID++
			data.purchases = append(data.purchases, purchase)
			data.transactions = append(data.transactions, transaction)
			data.auditLogs = append(data.auditLogs, purchaseAuditLog(auditLogID, purchase, transaction, createdAt))
			purchaseID++
			auditLogID++
		} else {
			accountID := accountIDs[(operation*3)%len(accountIDs)]
			amount := normalAmount(operation)
			transactionType := domain.TransactionTypeWithdrawal
			direction := domain.TransactionDirectionDebit
			description := "Benchmark withdrawal"

			if operation%2 == 0 || accountBalances[accountID].Cmp(amount) < 0 {
				transactionType = domain.TransactionTypeDeposit
				direction = domain.TransactionDirectionCredit
				description = "Benchmark deposit"
			}
			if operation%50 == 0 {
				amount = cfg.fraudThreshold.Add(decimal.NewFromInt(500))
				transactionType = domain.TransactionTypeDeposit
				direction = domain.TransactionDirectionCredit
				description = "Benchmark fraud-threshold deposit"
			}

			if direction == domain.TransactionDirectionCredit {
				accountBalances[accountID] = accountBalances[accountID].Add(amount)
			} else {
				accountBalances[accountID] = accountBalances[accountID].Sub(amount)
			}

			transaction := newTransaction(transactionID, accountID, transactionType, direction, amount, description, createdAt)
			transactionID++
			data.transactions = append(data.transactions, transaction)
			data.auditLogs = append(data.auditLogs, transactionAuditLog(auditLogID, transaction, createdAt))
			auditLogID++

			if amount.Cmp(cfg.fraudThreshold) > 0 {
				data.fraudChecks = append(data.fraudChecks, domain.FraudCheck{
					ID:            fraudCheckID,
					TransactionID: transaction.ID,
					RiskScore:     decimal.NewFromInt(15),
					Decision:      domain.FraudDecisionReview,
					CreatedAt:     createdAt,
				})
				fraudCheckID++
			}
		}

		operation++
	}
}

func normalAmount(operation int) decimal.Decimal {
	cents := int64(500 + (operation*37)%9500)
	return decimal.NewFromInt(cents).Div(decimal.NewFromInt(100))
}

func newTransaction(id uint64, accountID uint64, transactionType string, direction string, amount decimal.Decimal, description string, createdAt time.Time) domain.Transaction {
	return domain.Transaction{
		ID:          id,
		AccountID:   accountID,
		Type:        transactionType,
		Direction:   direction,
		Amount:      amount,
		Currency:    defaultCurrency,
		Status:      domain.TransactionStatusSuccess,
		Reference:   deterministicUUID("transaction", id),
		Description: description,
		CreatedAt:   createdAt,
	}
}

func deterministicUUID(entity string, id uint64) uuid.UUID {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte(fmt.Sprintf("banking-system:%s:%d", entity, id)))
}

func transactionAuditLog(id uint64, transaction domain.Transaction, createdAt time.Time) domain.AuditLog {
	entityID := transaction.ID
	userID := uint64(1)
	return domain.AuditLog{
		ID:         id,
		UserID:     &userID,
		Action:     "BENCHMARK_TRANSACTION",
		EntityType: "TRANSACTION",
		EntityID:   &entityID,
		Metadata: domain.JSONMap{
			"accountId": transaction.AccountID,
			"amount":    transaction.Amount.StringFixed(4),
			"currency":  transaction.Currency,
			"reference": transaction.Reference.String(),
			"type":      transaction.Type,
			"direction": transaction.Direction,
		},
		CreatedAt: createdAt,
	}
}

func transferAuditLog(id uint64, transfer domain.Transfer, debit domain.Transaction, credit domain.Transaction, createdAt time.Time) domain.AuditLog {
	entityID := transfer.ID
	userID := uint64(1)
	return domain.AuditLog{
		ID:         id,
		UserID:     &userID,
		Action:     "BENCHMARK_TRANSFER",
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
		CreatedAt: createdAt,
	}
}

func purchaseAuditLog(id uint64, purchase domain.Purchase, transaction domain.Transaction, createdAt time.Time) domain.AuditLog {
	entityID := purchase.ID
	userID := uint64(1)
	return domain.AuditLog{
		ID:         id,
		UserID:     &userID,
		Action:     "BENCHMARK_PURCHASE",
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
		CreatedAt: createdAt,
	}
}

func writeSeedData(db *gorm.DB, cfg seedConfig, data seedData) error {
	if cfg.reset {
		if err := resetDatabase(db); err != nil {
			return err
		}
	}

	if err := insertInBatches(db, data.users, cfg.batchSize); err != nil {
		return fmt.Errorf("insert users: %w", err)
	}
	if err := insertInBatches(db, data.accounts, cfg.batchSize); err != nil {
		return fmt.Errorf("insert accounts: %w", err)
	}
	if err := insertInBatches(db, data.merchants, cfg.batchSize); err != nil {
		return fmt.Errorf("insert merchants: %w", err)
	}
	if err := insertInBatches(db, data.transactions, cfg.batchSize); err != nil {
		return fmt.Errorf("insert transactions: %w", err)
	}
	if err := insertInBatches(db, data.transfers, cfg.batchSize); err != nil {
		return fmt.Errorf("insert transfers: %w", err)
	}
	if err := insertInBatches(db, data.purchases, cfg.batchSize); err != nil {
		return fmt.Errorf("insert purchases: %w", err)
	}
	if err := insertInBatches(db, data.fraudChecks, cfg.batchSize); err != nil {
		return fmt.Errorf("insert fraud checks: %w", err)
	}
	if err := insertInBatches(db, data.auditLogs, cfg.batchSize); err != nil {
		return fmt.Errorf("insert audit logs: %w", err)
	}

	return resetSequences(db)
}

func resetDatabase(db *gorm.DB) error {
	return db.Exec(`
		TRUNCATE TABLE
			audit_logs,
			fraud_checks,
			purchases,
			transfers,
			transactions,
			merchants,
			accounts,
			users
		RESTART IDENTITY CASCADE
	`).Error
}

func insertInBatches[T any](db *gorm.DB, records []T, batchSize int) error {
	for start := 0; start < len(records); start += batchSize {
		end := start + batchSize
		if end > len(records) {
			end = len(records)
		}
		if err := db.Create(records[start:end]).Error; err != nil {
			return err
		}
	}
	return nil
}

func resetSequences(db *gorm.DB) error {
	sequences := []struct {
		name  string
		table string
	}{
		{"users_id_seq", "users"},
		{"accounts_id_seq", "accounts"},
		{"transactions_id_seq", "transactions"},
		{"transfers_id_seq", "transfers"},
		{"merchants_id_seq", "merchants"},
		{"purchases_id_seq", "purchases"},
		{"fraud_checks_id_seq", "fraud_checks"},
		{"audit_logs_id_seq", "audit_logs"},
	}

	for _, sequence := range sequences {
		query := fmt.Sprintf("SELECT setval('%s', COALESCE((SELECT MAX(id) FROM %s), 1))", sequence.name, sequence.table)
		if err := db.Exec(query).Error; err != nil {
			return err
		}
	}

	return nil
}
