package model

import (
	"context"
	"os"
	"time"

	"entgo.io/ent/dialect/sql/schema"
	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/sirupsen/logrus"
	"github.com/uptrace/opentelemetry-go-extra/otelgorm"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var conn *gorm.DB
var EntClient *ent.Client

const (
	OtelTracerKey = "otel-go-contrib-tracer"
)

type Tabler interface {
	TableName() string
}

func InitDB() {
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
	if err := db.Use(otelgorm.NewPlugin()); err != nil {
		logrus.Panicln(err)
	}

	sqlDB, err := db.DB()
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	conn = db

	entClient, err := ent.Open("postgres", dburl)

	if err != nil {
		logrus.Panicln(err)
	}

	if err := entClient.Schema.Create(
		context.Background(),
		schema.WithForeignKeys(false),
	); err != nil {
		logrus.Panicln(err)
	}

	EntClient = entClient
	logrus.Infoln("ent clientconnected")
}

func Clean() {
	EntClient.Close()
}
