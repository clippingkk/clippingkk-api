// +build !release

package config

const (
	// RedisHost is redis addr
	RedisHost = "localhost:6379"
	// RedisDB is redis database selected default
	RedisDB = 0
	// APIPort is http server port
	APIPort = "localhost:9654"
	// DBConnectionURL is string that provide to postgres
	DBConnectionURL = "host=localhost user=postgres password=admin dbname=clippingkk sslmode=disable"
	// IsDev check this env is dev or not
	IsDev = true
	// JWTSecret is secret for jwt
	JWTSecret = "WpfGoHJOPEOJanjp1gOKqA7SVZya62RUUVhf4HU3rkpi2tUm2PoEtmuMyaWpLjOj"

	AliYunAccessKey       = "LTAIt10NeeF0ksKj"
	AliYunAccessKeySecret = "L97s8mVLqmxlaYgpALGiXbO6iowY5h"
	NRKey                 = "e7d539a08f3e1f7b1b9291c28d2ca6f275ea4d2a"
	SentryDSN             = ""
	QiniuAccessKey        = "pkZuicLquRswTTjygYXFgpUfVzpvIwa3-i5cHfe-"
	QiniuSecretKey        = "BG6vZZFYimQqHgZmvmuzXSb8KK_5A5b0HZf0l9iB"
	QiniuBucket           = "iamhele-com"

	GithubClientID     = "3659f6b0ecfe917d69e6"
	GithubClientSecret = "187ad6d47aa63d2af3f7267bbf1704d57889efac"
)
