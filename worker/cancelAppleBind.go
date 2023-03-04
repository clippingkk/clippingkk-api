package worker

import (
	"context"
	"errors"

	"github.com/clippingkk/clippingkk-api/ent/externalaccount"
	"github.com/clippingkk/clippingkk-api/ent/user"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/hibiken/asynq"
)

func cancelAppleBind(ctx context.Context, t *asynq.Task) error {
	appleUniqueID := string(t.Payload())

	ea, err := model.
		EntClient.
		ExternalAccount.
		Query().
		Where(externalaccount.AppleUnique(appleUniqueID)).
		Only(ctx)

	if err != nil {
		return err
	}

	uu, err := model.EntClient.User.Query().Where(user.ID(ea.UserId)).Only(ctx)
	if err != nil {
		return err
	}

	// 目前暂不支持非审核情况解绑账户
	if uu.Email != AUDITING_EMAIL_FOR_WECHAT_MP {
		return errors.New("目前暂不支持非审核情况解绑账户")
	}

	err = model.
		EntClient.
		ExternalAccount.
		Update().
		Where(externalaccount.UserId(uu.ID)).
		SetAppleUnique("").
		Exec(ctx)

	return err
}
