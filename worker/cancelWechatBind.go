package worker

import (
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/getsentry/raven-go"
	"github.com/jrallison/go-workers"
)

const AUDITING_EMAIL_FOR_WECHAT_MP = "wechat.mp.aduiting@annatarhe.com"

func cancelWechatBind(msg *workers.Msg) {
	email := msg.Args().MustString()

	// 目前暂不支持非审核情况解绑账户
	if email != AUDITING_EMAIL_FOR_WECHAT_MP {
		return
	}

	// TODO: 解绑
	wechatService := model.NewWechatService(db.Redis, model.NewUserService(db.DB))

	if err := wechatService.UnbindByEmail(email); err != nil {
		raven.CaptureErrorAndWait(err, nil)
		return
	}

	return
}
