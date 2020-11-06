package model

import (
	"os"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var conn *gorm.DB

type Tabler interface {
	TableName() string
}

func init() {
	dburl := os.Getenv("DB_URL")

	if dburl == "" {
		dburl = config.DBConnectionURL
	}
	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  dburl,
		PreferSimpleProtocol: true,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		logrus.Panicln(err)
	}

	sqlDB, err := db.DB()
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	conn = db
}

func Clean() {
}
