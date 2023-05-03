package schema

import (
	"context"
	"net/http"
	"time"

	"github.com/clippingkk/clippingkk-api/ent/clipping"
	"github.com/clippingkk/clippingkk-api/ent/externalaccount"
	"github.com/clippingkk/clippingkk-api/ent/userconnects"
	"github.com/clippingkk/clippingkk-api/model"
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

	myIOSDeviceId, err := model.
		EntClient.
		ExternalAccount.
		Query().
		Where(externalaccount.UserId(userID)).
		Select(externalaccount.FieldIosDeviceId).
		String(ctx)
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
		// TODO: send a welcome confetti email to the user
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

	if len(allTargets) == 0 {
		result = true
		return
	}

	iosDeviceList, err := model.
		EntClient.
		ExternalAccount.
		Query().
		Where(externalaccount.UserIdIn(allTargets...)).
		Where(externalaccount.IosDeviceIdNEQ("")).
		Select(externalaccount.FieldIosDeviceId).
		Strings(ctx)
	if err != nil {
		return
	}

	if myIOSDeviceId != "" {
		iosDeviceList = append(iosDeviceList, myIOSDeviceId)
	}

	for _, deviceToken := range iosDeviceList {
		err = appleService.PushUserUpdatedClippings(ctx, *u, deviceToken)
		if err != nil {
			return
		}
	}

	result = true
	return
}
