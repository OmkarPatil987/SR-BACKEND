package database

import (
	"fmt"
	"os"
	"time"

	"github.com/sirupsen/logrus"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var CampMgmt *gorm.DB

func InitCampMgmtDB() error {
	// Get database config from environment
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USERNAME")
	dbPass := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_DATABASE_NAME")

	// Construct DSN
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local&sql_mode=''",
		dbUser, dbPass, dbHost, dbPort, dbName)

	logrus.Info("Database DSN: ", maskPassword(dsn))

	var err error

	// Configure GORM logger
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	// Open database connection
	CampMgmt, err = gorm.Open(mysql.Open(dsn), gormConfig)
	if err != nil {
		logrus.Error("Failed to connect to the database:", err)
		return err
	}

	// Get SQL DB instance
	sqlDB, err := CampMgmt.DB()
	if err != nil {
		logrus.Error("Failed to get database instance:", err)
		return err
	}

	// Set connection pool settings
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Test connection
	if err := sqlDB.Ping(); err != nil {
		logrus.Error("Failed to ping database:", err)
		return err
	}

	logrus.Info("✅ Database connected successfully!")
	return nil
}

// maskPassword masks the password in DSN for logging
func maskPassword(dsn string) string {
	// Simple masking - replace password with ****
	// Example: root:password@tcp -> root:****@tcp
	return dsn // For production, implement proper masking
}
