package schema

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type appleAuthArgs struct {
	Code     string
	Platform string // ios, android, web
}

var appleService = model.NewAppleService(config.AppleAuthP8Secret)

func (*QueryResolver) AppleAuth(ctx context.Context, args appleAuthArgs) (authResponse, error) {
	result := authResponse{}
	isWeb := false

	if args.Platform == "web" {
		isWeb = true
	}

	logrus.Println(isWeb)
	resp, err := appleService.DoWebAuth(args.Code)
	if err != nil {
		return result, err
	}
	ea := &model.ExternalAccount{
		// AppleUnique: resp.Unique,
	}

	err = ea.LoadByAppleUnique()
	if err == nil {
		u := &model.User{
			ID: ea.UserID,
		}
		if exp := u.LoadByID(u.ID); exp != nil {
			return result, exp
		}

		result.user = *u
		return result, nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return result, err
	}

	// 啥账户都没有，创建外部账户
	if exp := ea.Create(); exp != nil {
		return result, exp
	}

	fakeEmail := fmt.Sprintf("apple.%s.%s@clippingkk.annatarhe.com", args.Platform, resp.Unique)
	// 创建账户
	user := &model.User{
		// TODO, check apple service response
		Name:      "NULL",
		Email:     fakeEmail,
		Pwd:       "not_allow_to_login",
		Avatar:    "",
		Checked:   true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := user.Create(); err != nil {
		return result, err
	}

	if err := ea.BindAppleUnique(user.ID); err != nil {
		return result, err
	}
	ea.UserID = user.ID
	result.user = *user
	return result, nil

}
