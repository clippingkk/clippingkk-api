package worker

import (
	"context"
	"errors"
	"fmt"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/model"
	workers "github.com/digitalocean/go-workers2"
	"github.com/getsentry/sentry-go"
	"github.com/sirupsen/logrus"
)

func GetCancelJobIDKey(uid int) string {
	return fmt.Sprintf("worker:user:%d:del:cancel", uid)
}

func destroyUserAccount(msg *workers.Msg) error {
	id := msg.Args().MustInt()
	jid := msg.Jid()

	var targetJid string
	err := db.Cache.Get(context.Background(), GetCancelJobIDKey(id), &targetJid)
	if err != nil {
		return err
	}

	if jid != targetJid {
		return errors.New("cancel delete")
	}

	u := &model.User{
		ID: id,
	}

	logrus.Info("destroy user", id)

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
