package config

import (
	_ "embed"

	"github.com/kelseyhightower/envconfig"
	"github.com/sirupsen/logrus"
)

type RuntimeConfig struct {
	// AppleAuthP8 string `envconfig:"APPLE_AUTH_P8" default:"./clippingkk.ios.AuthKey_R5P8KKL875.p8"`
	AppleAuthRedirectUri string `envconfig:"APPLE_AUTH_REDIRECT_URI" default:"https://98a9-101-87-176-213.ap.ngrok.io/api/v2/auth/apple"`
	AppleAuthTeamID      string `envconfig:"APPLE_AUTH_TEAM_ID" default:"VY3AP6C55K"`
	AppleAuthKeyID       string `envconfig:"APPLE_AUTH_KEY_ID" default:"R5P8KKL875"`
	AppleAuthServiceID   string `envconfig:"APPLE_AUTH_SERVICE_ID" default:"com.annatarhe.clippingkk"`
	AppleAuthAppPkgName  string `envconfig:"APPLE_AUTH_APP_PKG" default:"com.annatarhe.clippingkk.clippingkk-ios"`
}

//go:embed clippingkk.ios.AuthKey_R5P8KKL875.p8
var AppleAuthP8Secret string
var runtimeConfig RuntimeConfig

func GetRuntimeConfig() RuntimeConfig {
	return runtimeConfig
}

func init() {
	var rc RuntimeConfig
	err := envconfig.Process("clippingkk", &rc)
	if err != nil {
		logrus.Panicln(err)
	}

	runtimeConfig = rc
}
