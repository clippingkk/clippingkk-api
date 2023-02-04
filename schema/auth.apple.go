package schema

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/externalaccount"
	"github.com/clippingkk/clippingkk-api/ent/user"
	"github.com/clippingkk/clippingkk-api/model"
)

type appleLoginPlatforms string

const (
	appleLoginPlatformWeb     appleLoginPlatforms = "web"
	appleLoginPlatformIOS     appleLoginPlatforms = "iOS"
	appleLoginPlatformAndroid appleLoginPlatforms = "android"
)

type appleVerifyPayloadArgs struct {
	Code     string
	IdToken  string
	State    string
	Platform appleLoginPlatforms
}
type appleAuthArgs struct {
	Payload appleVerifyPayloadArgs
}

func (QueryResolver) LoginByApple(ctx context.Context, args appleAuthArgs) (result authResponse, err error) {
	isWeb := false
	result.isFrom3rdPart = true

	if args.Payload.Platform == appleLoginPlatformWeb {
		isWeb = true
	}

	var authResp model.AppleAuthResponse
	if isWeb {
		authResp, err = appleService.DoWebAuth(ctx, args.Payload.Code)
	} else {
		authResp, err = appleService.DoAppAuth(ctx, args.Payload.Code)
	}

	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return result, err
	}

	ea, err := model.EntClient.
		ExternalAccount.
		Query().
		Where(externalaccount.AppleUnique(authResp.Unique)).
		Only(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			err = NewGraphQLHttpError(http.StatusInternalServerError, err)
			return result, err
		}
		err = nil
		return
	}

	// FIXME: check `deleted_at` field
	theUser, err := model.EntClient.User.Get(ctx, ea.UserId)
	if err != nil {
		return
	}

	mu := &model.User{}
	mu.FromEnt(theUser)
	result.user = *mu
	result.requestUserID = theUser.ID
	return result, nil
}

type bindAppleUniqueArgs struct {
	Phone   *string
	Code    *string
	Payload appleVerifyPayloadArgs
}

func (QueryResolver) BindAppleUnique(ctx context.Context, args bindAppleUniqueArgs) (resp authResponse, err error) {
	appleResp, err := appleService.GetUserInfo(ctx, args.Payload.IdToken)
	if err != nil {
		return
	}

	// 直接创建用户
	if args.Phone == nil && args.Code == nil {
		tx, err := model.EntClient.Tx(ctx)
		if err != nil {
			return resp, err
		}

		userID := ctx.Value("userId").(int)
		var uu *ent.User
		if userID == 0 {
			uu, err = tx.
				User.
				Create().
				SetEmail(appleResp.Email).
				SetName("user." + appleResp.Unique).
				SetPhone("").
				SetPwd("apple_user").
				SetChecked(true).
				Save(ctx)
		} else {
			// 已登录用户直接绑定
			uu, err = tx.User.Get(ctx, userID)
		}
		if err != nil {
			tx.Rollback()
			return resp, err
		}

		err = tx.ExternalAccount.Create().
			SetAppleUnique(appleResp.Unique).
			SetUserId(uu.ID).
			OnConflictColumns(externalaccount.FieldUserId).
			UpdateAppleUnique().
			Exec(ctx)
		if err != nil {
			tx.Rollback()
			return resp, err
		}
		err = tx.Commit()
		if err != nil {
			return resp, err
		}

		mu := &model.User{}
		mu.FromEnt(uu)
		resp.user = *mu
		resp.requestUserID = uu.ID
		return resp, nil
	}

	// 绑定手机号
	err = lcServcie.VerifySmsCode(*args.Phone, *args.Code)
	if err != nil {
		return
	}

	tx, err := model.EntClient.Tx(ctx)
	if err != nil {
		return
	}

	phone := *args.Phone

	// mobile phone from china
	if strings.HasPrefix(phone, "1") && len(phone) == 11 {
		phone = "86" + phone
	}
	// ignore first +
	phone = strings.TrimPrefix(phone, "+")

	authedUser, err := tx.User.Query().Where(user.Phone(phone)).Only(ctx)

	if err != nil {
		tx.Rollback()
		return
	}

	ea, err := tx.
		ExternalAccount.
		Query().
		Where(externalaccount.AppleUnique(appleResp.Unique)).
		Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		tx.Rollback()
		return
	}
	if err == nil {
		// 之前有 apple unique, 确认一下 email 是不是自己就好。
		// 如果不是自己，得弹框报错了
		pu, exp := tx.User.Get(ctx, ea.UserId)
		// ea 必定从属于个 user
		if exp != nil {
			tx.Rollback()
			return resp, exp
		}
		if pu.Email != appleResp.Email {
			tx.Rollback()
			err = errors.New("authed user not equal to apple id")
			return
		}
		// 是自己直接登陆
		mu := &model.User{}
		mu.FromEnt(pu)
		resp.user = *mu
		resp.requestUserID = pu.ID
		err = nil
		return
	}
	// 这里肯定没有 ea 了，那么创建并绑定就好
	err = nil
	_, err = tx.
		ExternalAccount.
		Create().
		SetUserId(authedUser.ID).
		SetAppleUnique(appleResp.Unique).
		Save(ctx)

	if err != nil {
		tx.Rollback()
		return
	}

	tx.Commit()
	mu := &model.User{}
	mu.FromEnt(authedUser)
	resp.user = *mu
	resp.requestUserID = authedUser.ID
	return
}
