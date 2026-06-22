package model

import (
	"context"

	"github.com/clippingkk/clippingkk-api/config"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
)

func GetGithubAccessToken(ctx context.Context, code string) (string, error) {
	rc := config.GetRuntimeConfig()
	oauthConfig := oauth2.Config{
		Endpoint:     github.Endpoint,
		ClientID:     rc.GithubClientID,
		ClientSecret: rc.GithubClientSecret,
	}
	token, err := oauthConfig.Exchange(ctx, code)
	if err != nil {
		return "", err
	}

	return token.AccessToken, nil
}
