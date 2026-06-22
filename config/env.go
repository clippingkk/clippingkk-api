package config

import (
	_ "embed"
	"flag"
	"os"
	"path"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
	"github.com/sirupsen/logrus"
)

type RuntimeConfig struct {
	// AppleAuthP8 string `envconfig:"APPLE_AUTH_P8" default:"./clippingkk.ios.AuthKey_R5P8KKL875.p8"`
	AppleAuthRedirectUri string `envconfig:"APPLE_AUTH_REDIRECT_URI"`
	AppleAuthTeamID      string `envconfig:"APPLE_AUTH_TEAM_ID"`
	AppleAuthKeyID       string `envconfig:"APPLE_AUTH_KEY_ID"`
	AppleAuthServiceID   string `envconfig:"APPLE_AUTH_SERVICE_ID"`
	AppleAuthAppPkgName  string `envconfig:"APPLE_AUTH_APP_PKG"`

	DbUrl             string   `envconfig:"DB_URL" default:"host=localhost user=postgres password=admin dbname=clippingkk sslmode=disable"`
	RedisUrl          string   `envconfig:"REDIS_URL" default:"redis://localhost:6379/0"`
	SentryDSN         string   `envconfig:"SENTRY_DSN"`
	MoralisKey        string   `envconfig:"MORALIS_KEY"`
	CfTurnstileSecret string   `envconfig:"CF_TURNSTILE_SECRET" required:"true"`
	RootUsers         []string `envconfig:"ROOT_USERS"`

	LCAppID  string `envconfig:"LC_APP_ID"`
	LCAppKey string `envconfig:"LC_APP_KEY"`

	StripeSecret                string `envconfig:"STRIPE_SECRET" required:"true"`
	StripeWebhookEndpointSecret string `envconfig:"STRIPE_WEBHOOK_ENDPOINT_SECRET"`
	OpenAIAPIKey                string `envconfig:"OPENAI_KEY" required:"true"`
	WenquToken                  string `envconfig:"WENQU_TOKEN" required:"true"`
	Debug                       bool   `envconfig:"DEBUG" default:"false"`
	IsDev                       bool   `envconfig:"IS_DEV" default:"true"`
	APIPort                     string `envconfig:"API_PORT" default:":19654"`
	JwtSecret                   string `envconfig:"JWT_SECRET" default:"WpfGoHJOPEOJanjp1gOKqA7SVZya62RUUVhf4HU3rkpi2tUm2PoEtmuMyaWpLjOj"`
	FeHost                      string `envconfig:"FE_HOST" default:"https://clippingkk.annatarhe.com"`
	OpenAIBaseURL               string `envconfig:"OPENAI_BASE_URL" default:"https://api.openai.com/v1"`
	PromptPalEndpoint           string `envconfig:"CK_PROMPTPAL_ENDPOINT" default:"https://prompt-pal.annatarhe.com"`
	PromptPalAPIToken           string `envconfig:"CK_PROMPTPAL_API_TOKEN"`
	ResendAPIKey                string `envconfig:"RESEND_API_KEY"`
	S3Bucket                    string `envconfig:"S3_BUCKET" required:"true"`
	S3Host                      string `envconfig:"S3_HOST" required:"true"`
	S3AccessKey                 string `envconfig:"S3_ACCESS_KEY" required:"true"`
	S3SecretKey                 string `envconfig:"S3_SECRET_KEY" required:"true"`

	GithubClientID     string `envconfig:"GITHUB_CLIENT_ID"`
	GithubClientSecret string `envconfig:"GITHUB_CLIENT_SECRET"`
	WechatAppID        string `envconfig:"WECHAT_APPID"`
	WechatSecret       string `envconfig:"WECHAT_SECRET"`
	NewRelicKey        string `envconfig:"NEWRELIC_KEY"`
	EthGateway         string `envconfig:"ETH_GATEWAY"`
}

//go:embed clippingkk.ios.AuthKey_R5P8KKL875.p8
var AppleAuthP8Secret string

//go:embed ck.encrypt.priv
var CKEncryptPrivKey []byte

//go:embed ck.encrypt.pub
var CKEncryptPubKey []byte

var runtimeConfig RuntimeConfig

func GetRuntimeConfig() RuntimeConfig {
	return runtimeConfig
}

func Init() {
	// Load the prod env file in prod and the testing env file in tests.
	// A missing dotenv file is not fatal: in production (e.g. Docker) the
	// configuration is injected into the real process environment instead,
	// and envconfig below reads it from there.
	if flag.Lookup("test.v") == nil {
		if err := godotenv.Load(); err != nil {
			logrus.Infoln("no .env file loaded, reading config from the environment:", err)
		}
	} else {
		wd, _ := os.Getwd()
		rt := path.Join(wd, "..")
		if err := godotenv.Load(rt + "/.env.testing"); err != nil {
			logrus.Infoln("no .env.testing file loaded, reading config from the environment:", err)
		}
	}

	var rc RuntimeConfig
	if err := envconfig.Process("clippingkk", &rc); err != nil {
		logrus.Panicln(err)
	}

	runtimeConfig = rc
}
