package model

import (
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
	db, err := gorm.Open(postgres.Open(config.DBConnectionURL), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		logrus.Panicln(err)
	}

	conn = db
}

func Clean() {
}
