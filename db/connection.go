package db

import (
	"context"
	"os"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/jmoiron/sqlx"
	"github.com/sirupsen/logrus"

	"github.com/go-redis/redis/v8"
	_ "github.com/lib/pq"
)

// DB postgres instance
var DB *sqlx.DB

// Redis redis client instance
var Redis *redis.Client

func InitDB() *sqlx.DB {
	dburl := os.Getenv("DB_URL")

	if dburl == "" {
		dburl = config.DBConnectionURL
	}

	logrus.Println(dburl)

	db, err := sqlx.Connect("postgres", dburl)
	if err != nil {
		panic(err)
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

	_, err := client.Ping(context.Background()).Result()
	if err != nil {
		panic(err)
	}
	logrus.Println("redis connected")
	Redis = client
	return client
}

func Clean() {
	Redis.Close()
	DB.Close()
}
