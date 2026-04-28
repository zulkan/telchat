package db

import (
	"fmt"

	"telchat-go/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(databaseURL string) (*gorm.DB, error) {
	database, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("connect db: %w", err)
	}

	if err := database.AutoMigrate(
		&models.User{},
		&models.BotMessage{},
		&models.VerificationToken{},
		&models.LoginToken{},
		&models.Wallet{},
		&models.Transaction{},
		&models.Category{},
		&models.Budget{},
		&models.Rule{},
	); err != nil {
		return nil, fmt.Errorf("auto migrate: %w", err)
	}

	return database, nil
}
