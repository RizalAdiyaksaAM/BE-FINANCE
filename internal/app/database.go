package app

import (
	"BE-FINANCE/internal/infrastructure/config"

	"gorm.io/gorm"
)

func InitDatabase() (*gorm.DB, error) {
	return config.InitPostgre()
}

func CloseDatabase(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
