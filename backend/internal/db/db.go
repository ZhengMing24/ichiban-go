package db

import (
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"ichibango-backend/internal/models"
)

// Every connection gives up instead of waiting forever, so a hot product's row lock
// can't hold connections (and the whole pool) hostage; see IsBusy in handlers.
var sessionTimeouts = map[string]string{
	"lock_timeout":                        "3s",
	"statement_timeout":                   "15s",
	"idle_in_transaction_session_timeout": "30s",
}

func Connect(dsn string) (*gorm.DB, error) {
	pgxCfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	for k, v := range sessionTimeouts {
		pgxCfg.RuntimeParams[k] = v
	}
	sqlDB := stdlib.OpenDB(*pgxCfg)

	database, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{TranslateError: true})
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(25)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	if err := database.AutoMigrate(
		&models.User{},
		&models.Product{},
		&models.Prize{},
		&models.DrawRecord{},
		&models.ShopItem{},
		&models.ShopRedemption{},
		&models.Shipment{},
		&models.DailyTaskProgress{},
		&models.TopupOrder{},
		&models.PointAdjustment{},
	); err != nil {
		return nil, err
	}

	// "已售完" used to be a hand-picked status; it is now derived from remaining stock.
	if err := database.Model(&models.Product{}).Where("status = ?", "已售完").
		Update("status", "現貨").Error; err != nil {
		return nil, err
	}

	return database, nil
}
