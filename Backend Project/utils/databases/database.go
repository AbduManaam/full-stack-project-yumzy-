package databases

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const (
	dbRetryAttempts = 10
	dbRetryInterval = 2 * time.Second
)

func NewPostgresDB(cfgHost, cfgUser, cfgPassword, cfgDBName string, cfgPort int, sslMode string) *gorm.DB {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=%s",
		cfgHost, cfgUser, cfgPassword, cfgDBName, cfgPort, sslMode,
	)

	var db *gorm.DB
	var err error
	for attempt := 1; attempt <= dbRetryAttempts; attempt++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			break
		}
		log.Printf("database connection attempt %d/%d failed: %v", attempt, dbRetryAttempts, err)
		if attempt < dbRetryAttempts {
			time.Sleep(dbRetryInterval)
		} else {
			log.Fatalf("failed to connect to database after %d attempts: %v", dbRetryAttempts, err)
		}
	}

	// Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("failed to get underlying sql.DB: %v", err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	return db
}
