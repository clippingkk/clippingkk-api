package schema

import (
	"context"
	"net/http"
	"time"

	"github.com/clippingkk/clippingkk-api/ent/clipping"
	"github.com/clippingkk/clippingkk-api/ent/device"
	"github.com/clippingkk/clippingkk-api/ent/userconnects"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/getsentry/sentry-go"
	"github.com/sirupsen/logrus"
)

type onCreateClippingsHookArgs struct {
	StartedAt int32
}

func (QueryResolver) OnCreateClippingEnd(ctx context.Context, args onCreateClippingsHookArgs) (result bool, err error) {
	err = ensureLoggedIn(ctx)
	if err != nil {
		err = NewGraphQLHttpError(http.StatusForbidden, err)
		return
	}

	userID := ctx.Value("userId").(int)

	u, err := model.EntClient.User.Get(ctx, userID)
	if err != nil {
		return
	}

	startedAt := time.Unix(int64(args.StartedAt), 0)

	previousClippingsCount, err := model.
		EntClient.
		Clipping.
		Query().
		Where(clipping.CreatedBy(userID)).
		Where(clipping.CreatedAtLT(startedAt)).
		Count(ctx)

	if err != nil {
		return
	}
	if previousClippingsCount == 0 {
		// TODO: check the email first
		exp := mailService.SendFirstUploadMessage(u.Email)
		if exp != nil {
			sentry.CaptureException(exp)
			logrus.Errorln(exp)
		}
	}

	// find all followers and send notification to them(including myself)
	allTargets, err := model.
		EntClient.
		UserConnects.
		Query().
		Where(userconnects.Target(userID)).
		Where(userconnects.ConnectType(0)).
		Select(userconnects.FieldOwner).
		Ints(ctx)
	if err != nil {
		return
	}

	allTargets = append(allTargets, userID)

	if len(allTargets) == 0 {
		result = true
		return
	}

	// TODO: make it async and chunk it
	iosDeviceList, err := model.
		EntClient.
		Device.
		Query().
		Where(device.UserIdIn(allTargets...)).
		Where(device.OsEQ(device.OsIos)).
		Where(device.IosDeviceTokenNEQ("")).
		Select(device.FieldIosDeviceToken).
		Strings(ctx)
	if err != nil {
		return
	}

	for _, deviceToken := range iosDeviceList {
		err = appleService.PushUserUpdatedClippings(ctx, *u, deviceToken)
		if err != nil {
			logrus.Errorln(err)
			continue
		}
	}

	result = true
	return
}
