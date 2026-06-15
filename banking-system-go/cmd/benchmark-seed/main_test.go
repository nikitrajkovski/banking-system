package main

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func TestBuildSeedDataCreatesExpectedShape(t *testing.T) {
	cfg := seedConfig{
		benchmarkUsers:     2,
		accountsPerUser:    2,
		merchantCount:      5,
		transactionCount:   100,
		batchSize:          25,
		reset:              true,
		password:           defaultPassword,
		fraudThreshold:     decimal.NewFromInt(10000),
		benchmarkStartedAt: time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC),
	}

	data, err := buildSeedData(cfg)
	if err != nil {
		t.Fatalf("build seed data: %v", err)
	}

	if len(data.users) != 5 {
		t.Fatalf("expected 5 users, got %d", len(data.users))
	}
	if len(data.accounts) != 7 {
		t.Fatalf("expected 7 accounts, got %d", len(data.accounts))
	}
	if len(data.merchants) != 5 {
		t.Fatalf("expected 5 merchants, got %d", len(data.merchants))
	}
	if len(data.transactions) != cfg.transactionCount {
		t.Fatalf("expected %d transactions, got %d", cfg.transactionCount, len(data.transactions))
	}
	if len(data.transfers) == 0 {
		t.Fatal("expected generated transfers")
	}
	if len(data.purchases) == 0 {
		t.Fatal("expected generated purchases")
	}
	if len(data.fraudChecks) == 0 {
		t.Fatal("expected generated fraud checks")
	}
	if len(data.auditLogs) == 0 {
		t.Fatal("expected generated audit logs")
	}

	if data.users[0].Email != "admin@example.com" {
		t.Fatalf("expected known admin user first, got %q", data.users[0].Email)
	}
	if data.users[3].Email != "bench000001@example.com" {
		t.Fatalf("expected first benchmark user email, got %q", data.users[3].Email)
	}

	for _, account := range data.accounts {
		if account.Balance.IsNegative() {
			t.Fatalf("account %d has negative balance %s", account.ID, account.Balance)
		}
	}
}
