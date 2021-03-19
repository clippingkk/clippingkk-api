package worker

import (
	"errors"

	"github.com/clippingkk/clippingkk-api/model"
	workers "github.com/digitalocean/go-workers2"
	"github.com/getsentry/raven-go"
	"github.com/getsentry/sentry-go"
	"github.com/sirupsen/logrus"
)

const AUDITING_EMAIL_FOR_WECHAT_MP = "wechat.mp.aduiting@annatarhe.com"

func cancelWechatBind(msg *workers.Msg) error {
	email := msg.Args().MustString()

	// 目前暂不支持非审核情况解绑账户
	if email != AUDITING_EMAIL_FOR_WECHAT_MP {
		return errors.New("目前暂不支持非审核情况解绑账户")
	}

	u := &model.User{
		Email: email,
	}

	if err := u.LoadByEmail(); err != nil {
		raven.CaptureErrorAndWait(err, nil)
		return err
	}

	ea := &model.ExternalAccount{
		UserID: u.ID,
	}

	if err := ea.LoadByUserID(); err != nil {
		raven.CaptureErrorAndWait(err, nil)
		return err
	}

	if err := ea.Delete(); err != nil {
		raven.CaptureErrorAndWait(err, nil)
		return err
	}
	return nil
}

func destroyUserIfNotValid(msg *workers.Msg) error {
	id := msg.Args().MustInt()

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
		raven.CaptureErrorAndWait(err, nil)
		return err
	}

	if err := u.Delete(); err != nil {
		raven.CaptureErrorAndWait(err, nil)
		return err
	}
	return nil
}
