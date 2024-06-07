package schema

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/device"
	"github.com/clippingkk/clippingkk-api/ent/externalaccount"
	"github.com/clippingkk/clippingkk-api/ent/user"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/getsentry/sentry-go"
	"github.com/hibiken/asynq"
)

type appleLoginPlatforms string
type appleAuthVersion string

const (
	appleLoginPlatformWeb     appleLoginPlatforms = "web"
	appleLoginPlatformIOS     appleLoginPlatforms = "iOS"
	appleLoginPlatformAndroid appleLoginPlatforms = "android"

	appleAuthVersion2 appleAuthVersion = "v2"
	appleAuthVersion4 appleAuthVersion = "v4"
)

type appleVerifyPayloadArgs struct {
	Code     string
	IdToken  string
	State    string
	Version  *appleAuthVersion
	Platform appleLoginPlatforms
}
type appleAuthArgs struct {
	Payload appleVerifyPayloadArgs
}

func (QueryResolver) LoginByApple(ctx context.Context, args appleAuthArgs) (result authResponse, err error) {
	isWeb := false
	result.isFrom3rdPart = true

	// theUser2, err := model.EntClient.User.Get(ctx, 1)
	// mu2 := &model.User{}
	// mu2.FromEnt(theUser2)
	// result.user = *mu2
	// result.requestUserID = theUser2.ID
	// return result, nil

	if args.Payload.Platform == appleLoginPlatformWeb {
		isWeb = true
	}

	var authResp model.AppleAuthResponse
	if isWeb {
		redirectUri := ""

		if args.Payload.Version != nil {
			if *args.Payload.Version == appleAuthVersion4 {
				redirectUri = "https://clippingkk.annatarhe.com/auth/auth-v4"
			}
		}

		authResp, err = appleService.DoWebAuth(ctx, args.Payload.Code, redirectUri)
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

	err = nil

	// 这里没有 appleUniqueId 的 ea 了，但是可能有其他渠道绑定的 ea. 查一下
	// 有 uid 名下的 ea，所以只要更新 apple unique id 进去就好了
	// 没有对应 uid 的 ea 账户则需要新建一个 ea
	err = tx.ExternalAccount.Create().
		SetUserId(authedUser.ID).
		SetAppleUnique(appleResp.Unique).
		OnConflictColumns(externalaccount.FieldUserId).
		UpdateNewValues().
		Exec(ctx)

	if err != nil {
		tx.Rollback()
		return
	}

	tx.Commit()
	mu := &model.User{}
	mu.FromEnt(authedUser)
	resp.user = *mu
	resp.requestUserID = authedUser.ID

	if authedUser.Email == worker.AUDITING_EMAIL_FOR_WECHAT_MP {
		_, err := worker.WorkerProducer.EnqueueContext(ctx, worker.NewTaskCancelAppleBind(appleResp.Unique), asynq.ProcessIn(time.Hour))
		if err != nil {
			sentry.CaptureException(err)
		}
	}

	return
}

type bindDeviceTokenArgs struct {
	DeviceId       string
	DeviceName     string
	AppVersion     string
	Os             string
	OsVersion      string
	IosDeviceToken string
}

func (QueryResolver) BindDeviceToken(ctx context.Context, args bindDeviceTokenArgs) (userResponse, error) {
	var resp userResponse
	if err := ensureLoggedIn(ctx); err != nil {
		return resp, NewGraphQLHttpError(http.StatusForbidden, err)
	}
	userID := ctx.Value("userId").(int)

	tx, err := model.EntClient.Tx(ctx)

	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return resp, err
	}

	exist, err := tx.
		Device.
		Query().
		Where(device.IosDeviceToken(args.IosDeviceToken)).
		Where(device.UserId(userID)).
		Exist(ctx)

	if err != nil {
		tx.Rollback()
		return resp, NewGraphQLHttpError(http.StatusInternalServerError, err)
	}

	if !exist {
		err := tx.Device.Create().
			SetIosDeviceToken(args.IosDeviceToken).
			SetUserId(userID).
			SetDeviceId(args.DeviceId).
			SetDeviceName(args.DeviceName).
			SetOs(device.Os(args.Os)).
			SetOsVersion(args.OsVersion).
			SetAppVersion(args.AppVersion).
			Exec(ctx)

		if err != nil {
			tx.Rollback()
			return resp, NewGraphQLHttpError(http.StatusInternalServerError, err)
		}
	}

	u, err := tx.User.Get(ctx, userID)
	if err != nil {
		tx.Rollback()
		return resp, NewGraphQLHttpError(http.StatusInternalServerError, err)
	}

	if err := tx.Commit(); err != nil {
		return resp, NewGraphQLHttpError(http.StatusInternalServerError, err)
	}

	uu := &model.User{}
	uu.FromEnt(u)

	resp.user = *uu
	resp.requestUserID = userID
	resp.recentsPagination = pagination{
		Limit:  10,
		LastID: nil,
	}

	// err = appleService.PushUserUpdatedClippings(ctx, *u, args.IosDeviceToken)
	// if err != nil {
	// 	return resp, err
	// }

	return resp, nil
}
