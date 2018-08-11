package db

import (
	"fmt"
	"log"

	"github.com/jmoiron/sqlx"

	"github.com/go-redis/redis"
	_ "github.com/lib/pq"
	"github.com/revel/revel"
)

// DB postgres instance
var DB *sqlx.DB

// Redis redis client instance
var Redis *redis.Client

func InitDB() {
	config := revel.Config
	username, _ := config.String("db.username")
	pwd, _ := config.String("db.pwd")
	dbname, _ := config.String("db.dbname")
	inDocker, _ := config.Bool("inDocker")

	host := "localhost"
	if inDocker {
		host = "db"
	}

	dbPath := fmt.Sprintf("host=%s user=%s password=%s dbname=%s sslmode=disable", host, username, pwd, dbname)
	db, err := sqlx.Connect("postgres", dbPath)
	if err != nil {
		panic(err)
	}
	log.Println(db)
	db.MustExec(Schema)

	DB = db

	revel.INFO.Println("DB connected")
}

func InitRedis() {

	inDocker, _ := revel.Config.Bool("inDocker")
	host := "localhost"
	if inDocker {
		host = "redis"
	}

	host += ":6379"

	client := redis.NewClient(&redis.Options{
		Addr:     host,
		Password: "",
		DB:       0,
	})

	_, err := client.Ping().Result()
	if err != nil {
		panic(err)
	}
	revel.INFO.Println("redis connected")
	Redis = client
}
