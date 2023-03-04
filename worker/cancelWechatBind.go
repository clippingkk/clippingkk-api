package worker

import (
	"context"
	"errors"

	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/getsentry/sentry-go"
	"github.com/hibiken/asynq"
	"github.com/sirupsen/logrus"
)

const AUDITING_EMAIL_FOR_WECHAT_MP = "wechat.mp.aduiting@annatarhe.com"

func cancelWechatBind(ctx context.Context, t *asynq.Task) error {
	email := string(t.Payload())

	// 目前暂不支持非审核情况解绑账户
	if email != AUDITING_EMAIL_FOR_WECHAT_MP {
		return errors.New("目前暂不支持非审核情况解绑账户")
	}

	u := &model.User{
		Email: email,
	}

	if err := u.LoadByEmail(); err != nil {
		sentry.CaptureException(err)
		return err
	}

	ea := &model.ExternalAccount{
		UserID: u.ID,
	}

	if err := ea.LoadByUserID(); err != nil {
		sentry.CaptureException(err)
		return err
	}

	if err := ea.Delete(); err != nil {
		sentry.CaptureException(err)
		return err
	}
	return nil
}

func destroyUserIfNotValid(ctx context.Context, t *asynq.Task) error {
	id := utils.ByteArrayToInt(t.Payload())

	u := &model.User{
		ID: id,
	}

	logrus.Info("destroy user")
	if err := u.FetchByID(); err != nil {
		sentry.CaptureException(err)
		return err
	}

	if u.Checked {
		return nil
	}

	if err := u.LoadByID(u.ID); err != nil {
		sentry.CaptureException(err)
		return err
	}

	if err := u.Delete(); err != nil {
		sentry.CaptureException(err)
		return err
	}
	return nil
}
