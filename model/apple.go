package model

import (
	"context"
	"errors"

	"github.com/Timothylock/go-signin-with-apple/apple"
)

type AppleService interface {
	DoWebAuth(code string) (result appleAuthResponse, err error)
}

type appleService struct {
	clientID    string // native app use this
	serviceID   string // web app
	redirectURI string
	keyID       string
	teamID      string
	client      *apple.Client
	secret      string
}

func NewAppleService() AppleService {
	client := apple.New()
	return &appleService{
		secret:      "",
		keyID:       "VY3AP6C55K",
		serviceID:   "com.annatarhe.clippingkk",
		redirectURI: "http://localhost:8080/oauth/apple",
		client:      client,
	}
}

type appleAuthResponse struct {
	Unique         string
	Email          string
	EmailVerified  bool
	IsPrivateEmail bool
}

func (a appleService) DoWebAuth(code string) (result appleAuthResponse, err error) {
	// update secret
	secret, err := apple.GenerateClientSecret(a.secret, a.teamID, a.serviceID, a.keyID)

	if err != nil {
		return
	}

	vReq := apple.WebValidationTokenRequest{
		ClientID:     a.serviceID,
		ClientSecret: secret,
		Code:         code,
		RedirectURI:  a.redirectURI,
	}

	var resp apple.ValidationResponse
	err = a.client.VerifyWebToken(context.Background(), vReq, &resp)
	if err != nil {
		return
	}

	if resp.Error != "" {
		err = errors.New(resp.Error)
		return
	}

	// Get the unique user ID
	unique, err := apple.GetUniqueID(resp.IDToken)
	if err != nil {
		return
	}

	// Get the email
	claim, err := apple.GetClaims(resp.IDToken)
	if err != nil {
		return
	}

	email := (*claim)["email"]
	emailVerified := (*claim)["email_verified"]
	isPrivateEmail := (*claim)["is_private_email"]

	emailStr, ok := email.(string)

	if !ok {
		err = errors.New("parse email failed")
		return
	}

	result.Unique = unique
	result.Email = emailStr

	result.EmailVerified = emailVerified.(bool)
	result.IsPrivateEmail = isPrivateEmail.(bool)
	return
}
