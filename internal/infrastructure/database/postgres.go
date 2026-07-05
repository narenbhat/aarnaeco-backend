package database

import (
	"fmt"
	"time"

	"github.com/naren/b2b-backend/config"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewPostgresDB(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=UTC",
		cfg.DBHost,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBPort,
		cfg.DBSslMode,
	)

	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	if cfg.AppEnv == "production" {
		gormConfig.Logger = logger.Default.LogMode(logger.Error)
	}

	db, err := gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	if cfg.AppEnv != "production" && !cfg.DisableAutoMigrate {
		err = db.AutoMigrate(
			&entities.User{},
			&entities.Warehouse{},
			&entities.PickupRequest{},
			&entities.Tank{},
			&entities.AuctionLot{},
			&entities.Bid{},
			&entities.Dispute{},
			&entities.ZoneConfig{},
			&entities.CollectorShift{},
			&entities.CollectorIssue{},
			&entities.CollectorLocation{},
			&entities.InboundDelivery{},
			&entities.RejectionLog{},
			&entities.OutboundManifest{},
			&entities.StockReconciliation{},
			&entities.EmergencyIncident{},
			&entities.InterWarehouseTransfer{},
			&entities.PricingConfig{},
			&entities.PayoutTransaction{},
		)
		if err != nil {
			return nil, fmt.Errorf("failed to run db auto-migrations: %w", err)
		}
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// Set connection pool limits
	sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return db, nil
}
