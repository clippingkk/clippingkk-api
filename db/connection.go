package db

import (
	"log"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/config"
	"github.com/jmoiron/sqlx"

	"github.com/go-redis/redis"
	_ "github.com/lib/pq"
)

// DB postgres instance
var DB *sqlx.DB

// Redis redis client instance
var Redis *redis.Client

func InitDB() {
	db, err := sqlx.Connect("postgres", config.DBConnectionURL)
	if err != nil {
		panic(err)
	}
	log.Println(db)
	db.MustExec(Schema)

	DB = db
	log.Println("DB connected")
}

func InitRedis() {
	client := redis.NewClient(&redis.Options{
		Addr:     config.RedisHost,
		Password: "",
		DB:       config.RedisDB,
	})

	_, err := client.Ping().Result()
	if err != nil {
		panic(err)
	}
	log.Println("redis connected")
	Redis = client
}
