package worker

import (
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/getsentry/raven-go"
	"github.com/jrallison/go-workers"
	"github.com/sirupsen/logrus"
)

const AUDITING_EMAIL_FOR_WECHAT_MP = "wechat.mp.aduiting@annatarhe.com"

func cancelWechatBind(msg *workers.Msg) {
	email := msg.Args().MustString()

	// 目前暂不支持非审核情况解绑账户
	if email != AUDITING_EMAIL_FOR_WECHAT_MP {
		return
	}

	u := &model.User{
		Email: email,
	}

	if err := u.LoadByEmail(); err != nil {
		raven.CaptureErrorAndWait(err, nil)
		return
	}

	ea := &model.ExternalAccount{
		UserID: u.ID,
	}

	if err := ea.LoadByUserID(); err != nil {
		raven.CaptureErrorAndWait(err, nil)
		return
	}

	if err := ea.Delete(); err != nil {
		raven.CaptureErrorAndWait(err, nil)
		return
	}
	return
}

func destroyUserIfNotValid(msg *workers.Msg) {
	id := msg.Args().MustInt()

	u := &model.User{
		ID: id,
	}

	logrus.Info("destroy user")
	u.FetchByID()

	if u.Checked {
		return
	}

	if err := u.LoadByID(u.ID); err != nil {
		raven.CaptureErrorAndWait(err, nil)
		return
	}

	if err := u.Delete(); err != nil {
		raven.CaptureErrorAndWait(err, nil)
		return
	}
	return
}
