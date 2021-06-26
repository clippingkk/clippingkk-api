package schema

import (
	"context"
	"errors"

	"github.com/clippingkk/clippingkk-api/ent/userconnects"
	"github.com/clippingkk/clippingkk-api/model"
)

type followArgs struct {
	TargetUserID int32
}

func (QueryResolver) Follow(ctx context.Context, args followArgs) (bool, error) {
	userID := ctx.Value("userId").(int)

	_, err := model.EntClient.UserConnects.Create().
		SetOwner(userID).
		SetTarget(int(args.TargetUserID)).
		Save(ctx)
	if err != nil {
		return false, err
	}
	return true, nil
}
func (QueryResolver) UnFollow(ctx context.Context, args followArgs) (bool, error) {
	userID := ctx.Value("userId").(int)
	affectCount, err := model.EntClient.UserConnects.Delete().
		Where(userconnects.Owner(userID)).
		Where(userconnects.Target(int(args.TargetUserID))).
		Exec(ctx)
	if err != nil {
		return false, err
	}

	if affectCount == 0 {
		return false, errors.New("not followed yet")
	}

	return true, nil
}
