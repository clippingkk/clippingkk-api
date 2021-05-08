package db

import (
	"context"
	"os"
	"time"

	"github.com/bsm/redislock"
	"github.com/clippingkk/clippingkk-api/config"
	"github.com/go-redis/cache/v8"
	"github.com/go-redis/redis/extra/redisotel/v8"
	"github.com/go-redis/redis/v8"
	"github.com/go-redis/redis_rate/v9"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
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
	dburl := os.Getenv("DB_URL")

	if dburl == "" {
		dburl = config.DBConnectionURL
	}

	db, err := sqlx.Connect("postgres", dburl)
	if err != nil {
		logrus.Panicln(err)
	}
	logrus.Println(db)
	// db.DB.SetMaxOpenConns(50)

	DB = db
	logrus.Println("DB connected")
	return db
}

func InitRedis() *redis.Client {
	redisUrl := os.Getenv("REDIS_URL")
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
	client.AddHook(redisotel.NewTracingHook())

	_, err := client.Ping(context.Background()).Result()
	if err != nil {
		logrus.Println(err)
	}
	logrus.Println("redis connected")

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
