package config

import (
	"fmt"
	"log"

	"BE-FINANCE/internal/domain"

	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitPostgre() (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Jakarta",
		AppConfig.DBHost,
		AppConfig.DBUser,
		AppConfig.DBPass,
		AppConfig.DBName,
		AppConfig.DBPort,
	)

	db, err := gorm.Open(gormpostgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("gagal konek DB: %w", err)
	}

	if err := db.Exec("SELECT 1").Error; err != nil {
		return nil, fmt.Errorf("DB tidak bisa diakses: %w", err)
	}

	// Jika ingin mematikan migrasi, cukup comment baris di bawah ini.
	// autoMigrasiDBTable(db)

	return db, nil
}

func autoMigrasiDBTable(db *gorm.DB) {
	if err := db.AutoMigrate(
		&domain.User{},
		&domain.UserAuth{},
		&domain.Company{},
		&domain.CompanyUser{},
		&domain.Employee{},
		&domain.COA{},
		&domain.Vendor{},
		&domain.Customer{},
		&domain.Item{},
		&domain.Bank{},
	); err != nil {
		log.Fatalf("Gagal migrasi DB: %v", err)
	}

	fmt.Println("Migrasi DB selesai")
}
