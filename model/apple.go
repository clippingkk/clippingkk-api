package model

import (
	"context"
	"errors"

	"github.com/Timothylock/go-signin-with-apple/apple"
)

type AppleService interface {
	DoAuth(code string, isWeb bool) (result appleAuthResponse, err error)
}

type appleService struct {
	clientID    string // native app use this
	serviceID   string // web app
	redirectURI string
	keyID       string
	teamID      string
	client      *apple.Client
}

func NewAppleService() AppleService {
	client := apple.New()
	return &appleService{
		clientID:    "VY3AP6C55K",
		serviceID:   "com.annatarhe.clippingkk",
		redirectURI: "https://localhost:8080/oauth/apple",
		client:      client,
	}
}

type appleAuthResponse struct {
	Unique         string
	Email          string
	EmailVerified  bool
	IsPrivateEmail bool
}

func (a appleService) DoAuth(code string, isWeb bool) (result appleAuthResponse, err error) {
	cid := a.clientID

	if isWeb {
		cid = a.serviceID
	}

	// update secret
	secret, err := apple.GenerateClientSecret("TODO", a.teamID, cid, a.keyID)

	if err != nil {
		return
	}

	vReq := apple.AppValidationTokenRequest{
		ClientID:     cid,
		ClientSecret: secret,
		Code:         code,
	}

	if isWeb {
		vReq.ClientID = a.serviceID
	}

	var resp apple.ValidationResponse
	err = a.client.VerifyAppToken(context.Background(), vReq, &resp)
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
