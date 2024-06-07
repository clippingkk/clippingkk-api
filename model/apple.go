package model

import (
	"context"
	"errors"
	"fmt"

	"github.com/Timothylock/go-signin-with-apple/apple"
	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/device"
	"github.com/sideshow/apns2"
	"github.com/sideshow/apns2/payload"
	"github.com/sideshow/apns2/token"
	"github.com/sirupsen/logrus"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

type AppleService interface {
	DoWebAuth(ctx context.Context, code, redirectUri string) (result AppleAuthResponse, err error)
	DoAppAuth(ctx context.Context, code string) (result AppleAuthResponse, err error)
	GetUserInfo(ctx context.Context, idToken string) (result AppleAuthResponse, err error)
	PushUserUpdatedClippings(ctx context.Context, u ent.User, deviceToken string) error
	PushExportFinished(ctx context.Context, uid int, shouldCheckEmail bool) error
}

type appleService struct {
	clientID    string // native app use this
	serviceID   string // web app
	redirectURI string
	keyID       string
	teamID      string
	client      *apple.Client
	secret      string
	tracer      trace.Tracer

	// push service
	pushClient        *apns2.Client
	appPackageNameIos string
}

func NewAppleService(appleAuthP8Secret string) AppleService {
	client := apple.New()
	redirectUri := config.GetRuntimeConfig().AppleAuthRedirectUri

	s := &appleService{
		teamID:            config.GetRuntimeConfig().AppleAuthTeamID,
		secret:            appleAuthP8Secret,
		keyID:             config.GetRuntimeConfig().AppleAuthKeyID,
		clientID:          config.GetRuntimeConfig().AppleAuthAppPkgName,
		serviceID:         config.GetRuntimeConfig().AppleAuthServiceID,
		redirectURI:       redirectUri,
		client:            client,
		appPackageNameIos: config.GetRuntimeConfig().AppleAuthAppPkgName,
	}

	authKey, err := token.AuthKeyFromBytes([]byte(appleAuthP8Secret))
	if err != nil {
		logrus.Panicln("ios auth key error:", err)
	}

	token := &token.Token{
		AuthKey: authKey,
		TeamID:  config.GetRuntimeConfig().AppleAuthTeamID,
		KeyID:   config.GetRuntimeConfig().AppleAuthKeyID,
	}

	s.pushClient = apns2.NewTokenClient(token)
	s.tracer = otel.Tracer("apple")

	return s
}

type AppleAuthResponse struct {
	Unique         string
	Email          string
	EmailVerified  bool
	IsPrivateEmail bool
}

func (a appleService) DoWebAuth(ctx context.Context, code, redirectUri string) (result AppleAuthResponse, err error) {
	_, span := a.tracer.Start(ctx, "apple.webAuth")
	defer span.End()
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

	if redirectUri != "" {
		vReq.RedirectURI = redirectUri
	}

	var resp apple.ValidationResponse
	err = a.client.VerifyWebToken(ctx, vReq, &resp)
	if err != nil {
		return
	}

	if resp.Error != "" {
		err = errors.New(resp.Error + " " + resp.ErrorDescription)
		return
	}

	result, err = a.GetUserInfo(ctx, resp.IDToken)
	return
}

func (a appleService) DoAppAuth(ctx context.Context, code string) (result AppleAuthResponse, err error) {
	_, span := a.tracer.Start(ctx, "apple.appAuth")
	defer span.End()

	secret, err := apple.GenerateClientSecret(a.secret, a.teamID, a.clientID, a.keyID)

	if err != nil {
		span.RecordError(err)
		return
	}

	vReq := apple.AppValidationTokenRequest{
		ClientID:     a.clientID,
		ClientSecret: secret,
		Code:         code,
	}

	var resp apple.ValidationResponse
	err = a.client.VerifyAppToken(ctx, vReq, &resp)
	if err != nil {
		span.RecordError(err)
		return
	}

	if resp.Error != "" {
		err = errors.New(resp.Error + " " + resp.ErrorDescription)
		return
	}

	result, err = a.GetUserInfo(ctx, resp.IDToken)
	return
}

func (a appleService) GetUserInfo(ctx context.Context, idToken string) (result AppleAuthResponse, err error) {
	unique, err := apple.GetUniqueID(idToken)
	if err != nil {
		return
	}
	_, span := a.tracer.Start(ctx, "apple.getUserInfo")
	defer span.End()

	// Get the email
	claim, err := apple.GetClaims(idToken)
	if err != nil {
		span.RecordError(err)
		return
	}

	email := (*claim)["email"]
	emailVerified := (*claim)["email_verified"]
	isPrivateEmail := (*claim)["is_private_email"]

	if email == nil {
		err = errors.New("email not found")
		return
	}

	emailStr, ok := email.(string)

	if !ok {
		err = errors.New("parse email failed")
		return
	}
	result.Unique = unique
	result.Email = emailStr

	if emailVerified != nil && isPrivateEmail != nil {
		result.EmailVerified = emailVerified.(bool)
		result.IsPrivateEmail = isPrivateEmail.(bool)
	} else {
		result.EmailVerified = true
		result.IsPrivateEmail = true
	}
	return
}

func (a appleService) PushUserUpdatedClippings(ctx context.Context, u ent.User, deviceToken string) error {
	if a.pushClient == nil {
		return errors.New("no apple push service found")
	}

	_, span := a.tracer.Start(ctx, "apple.uploaded")
	defer span.End()

	pl := payload.
		NewPayload().
		Alert(fmt.Sprintf("%s just updated clippings~", u.Name)).
		ZeroBadge()

	notification := &apns2.Notification{}
	// notification.Payload(
	// notification.DeviceToken = "11aa01229f15f0f0c52029d8cf8cd0aeaf2365fe4cebc4af26cd6d76b7919ef7"
	notification.DeviceToken = deviceToken
	notification.Topic = a.appPackageNameIos
	notification.Payload = pl

	resp, err := a.pushClient.Push(notification)

	if err != nil {
		span.RecordError(err)
		return err
	}
	if !resp.Sent() {
		return fmt.Errorf("apple push service not sent: %v %v %v", resp.StatusCode, resp.ApnsID, resp.Reason)
	}

	return nil
}

func (a appleService) PushExportFinished(ctx context.Context, uid int, shouldCheckEmail bool) error {
	if a.pushClient == nil {
		return errors.New("no apple push service found")
	}
	_, span := a.tracer.Start(ctx, "apple.export.finish")
	defer span.End()

	pl := payload.
		NewPayload().
		Alert("Your clippings exported, please check it out").
		ZeroBadge()

	iosDeviceList, err := EntClient.
		Device.
		Query().
		Where(device.UserId(uid)).
		Where(device.OsEQ(device.OsIos)).
		Where(device.IosDeviceTokenNEQ("")).
		Select(device.FieldIosDeviceToken).
		Strings(ctx)
	if err != nil {
		span.RecordError(err)
		return err
	}

	for _, deviceToken := range iosDeviceList {
		notification := &apns2.Notification{}
		notification.DeviceToken = deviceToken
		notification.Topic = a.appPackageNameIos
		notification.Payload = pl

		resp, err := a.pushClient.Push(notification)

		if err != nil {
			span.RecordError(err)
			return err
		}
		if !resp.Sent() {
			return fmt.Errorf("apple push service not sent: %v %v %v", resp.StatusCode, resp.ApnsID, resp.Reason)
		}
	}

	return nil
}
