package db

import (
	"context"
	"time"

	"github.com/bsm/redislock"
	"github.com/clippingkk/clippingkk-api/config"
	"github.com/go-redis/cache/v9"
	"github.com/go-redis/redis_rate/v10"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

// DB postgres instance
var DB *sqlx.DB

// Redis redis client instance
var Redis *redis.Client
var Cache *cache.Cache
var Limiter *redis_rate.Limiter
var DistributedLocker *redislock.Client

func InitDB() *sqlx.DB {
	dburl := config.GetRuntimeConfig().DbUrl

	if dburl == "" {
		dburl = config.DBConnectionURL
	}

	db, err := sqlx.Connect("postgres", dburl)
	if err != nil {
		logrus.Panicln(err)
	}
	// db.DB.SetMaxOpenConns(50)

	DB = db
	logrus.Println("DB connected")

	return db
}

func InitRedis() *redis.Client {
	redisUrl := config.GetRuntimeConfig().RedisUrl
	var opt *redis.Options
	if redisUrl == "" {
		opt = &redis.Options{
			Addr:     config.RedisHost,
			Password: config.RedisPass,
			DB:       config.RedisDB,
		}
	} else {
		redisOpts, err := redis.ParseURL(redisUrl)
		if err != nil {
			logrus.Panicln(err)
		}
		opt = redisOpts
	}

	client := redis.NewClient(opt)
	if err := redisotel.InstrumentTracing(client); err != nil {
		logrus.Panicln(err)
	}
	if err := redisotel.InstrumentMetrics(client); err != nil {
		logrus.Panicln(err)
	}

	_, err := client.Ping(context.Background()).Result()
	if err != nil {
		logrus.Panicln(err)
	}

	Cache = cache.New(&cache.Options{
		Redis:      client,
		LocalCache: cache.NewTinyLFU(1<<10, time.Minute),
	})

	Redis = client

	Limiter = redis_rate.NewLimiter(client)
	DistributedLocker = redislock.New(client)

	return client
}

func Clean() {
	Redis.Close()
	DB.Close()
}
