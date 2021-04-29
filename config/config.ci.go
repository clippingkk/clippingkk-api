// +build ci

package config

const (
	// RedisHost is redis addr
	RedisHost = "localhost:6379"
	RedisPass = ""
	// RedisDB is redis database selected default
	RedisDB = 0
	// APIPort is http server port
	APIPort = "localhost:9654"
	// DBConnectionURL is string that provide to postgres
	DBConnectionURL = "host=localhost user=postgres password=admin dbname=clippingkkci sslmode=disable"
	// IsDev check this env is dev or not
	IsDev = false
	// JWTSecret is secret for jwt
	JWTSecret = "ujoierualdkjflasjgioreurjDSFAEREFAwerjljlkGGGd"

	AliYunAccessKey       = ""
	AliYunAccessKeySecret = ""
	NRKey                 = ""
	SentryDSN             = ""
	QiniuAccessKey        = ""
	QiniuSecretKey        = ""
	QiniuBucket           = ""

	GithubClientID     = ""
	GithubClientSecret = ""

	WECHAT_APPID  = ""
	WECHAT_SECRET = ""
	LC_APP_ID     = ""
	LC_APP_KEY    = ""
)
