package database

import (
	"banking-system-go/internal/domain"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(dsn string, autoMigrate bool) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if autoMigrate {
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
			return nil, err
		}
	}

	return db, nil
}
