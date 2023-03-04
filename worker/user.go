package worker

import (
	"context"
	"errors"
	"fmt"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/getsentry/sentry-go"
	"github.com/hibiken/asynq"
)

func GetCancelJobIDKey(uid int) string {
	return fmt.Sprintf("worker:user:%d:del:cancel", uid)
}

func destroyUserAccount(ctx context.Context, t *asynq.Task) error {
	id := utils.ByteArrayToInt(t.Payload())
	jid := t.ResultWriter().TaskID()

	var targetJid string
	err := db.Cache.Get(ctx, GetCancelJobIDKey(id), &targetJid)
	if err != nil {
		return err
	}

	if jid != targetJid {
		return errors.New("cancel delete")
	}

	u := &model.User{
		ID: id,
	}

	if err := u.FetchByID(); err != nil {
		sentry.CaptureException(err)
		return err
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
