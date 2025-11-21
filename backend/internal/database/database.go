package database

import (
	"fmt"
	"log"

	"findomax/backend/internal/config"
	"findomax/backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// Connect initializes the database connection
func Connect(cfg *config.Config) error {
	dsn := cfg.GetDSN()

	// Set logger level based on environment
	logLevel := logger.Silent
	if cfg.App.Env == "development" {
		logLevel = logger.Info
	}

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("✓ Database connected successfully")
	return nil
}

// AutoMigrate runs automatic migrations for all models
func AutoMigrate() error {
	err := DB.AutoMigrate(
		&models.User{},
		&models.Announcement{},
		&models.PoliceOffice{},
		&models.Transaction{},
		&models.Activity{},
		&models.OTPCode{},
		&models.PasswordReset{},
	)
	if err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	log.Println("✓ Database migrations completed")
	return nil
}

// EnablePostGIS enables the PostGIS extension
func EnablePostGIS() error {
	err := DB.Exec("CREATE EXTENSION IF NOT EXISTS postgis").Error
	if err != nil {
		return fmt.Errorf("failed to enable PostGIS: %w", err)
	}

	log.Println("✓ PostGIS extension enabled")
	return nil
}
