package model

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql/schema"
	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/sirupsen/logrus"
	"github.com/uptrace/opentelemetry-go-extra/otelgorm"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	_ "github.com/lib/pq"
)

var conn *gorm.DB
var EntClient *ent.Client

const (
	OtelTracerKey        = "otel-go-contrib-tracer"
	GinGraphQLContextKey = "gin-gql-ctx-key"
)

type GinGraphQLContextType struct {
	IP     string
	UserID int
}

type Tabler interface {
	TableName() string
}

func InitDB() {
	dburl := config.GetRuntimeConfig().DbUrl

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

	if config.GetRuntimeConfig().Debug {
		db = db.Debug()
	}

	sqlDB, err := db.DB()
	if err != nil {
		logrus.Panicln(err)
	}
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	conn = db

	entClient, err := ent.Open("postgres", dburl)

	if err != nil {
		logrus.Panicln(err)
		return
	}
	if config.GetRuntimeConfig().Debug {
		// entClient = entClient.Debug()
	}
	// logrus.Errorln("------------------------------------")

	// err = entClient.Schema.WriteTo(context.Background(), os.Stdout, schema.WithForeignKeys(false))

	// logrus.Errorln("------------------------------------")
	// logrus.Panicln(err)

	err = entClient.
		Schema.
		Create(
			context.Background(),
			schema.WithForeignKeys(false),
			schema.WithAtlas(false),
		)
	if err != nil {
		logrus.Panicln(err)
	}

	EntClient = entClient
	logrus.Infoln("ent clientconnected")
}

func Clean() {
	EntClient.Close()
}
