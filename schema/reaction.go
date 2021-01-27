package schema

import (
	"context"

	"github.com/clippingkk/clippingkk-api/model"
)

type createReactionArgs struct {
	Target   string
	TargetID int32
	Symbol   string
}

var reactionMapping = map[string]int{
	"clipping": 0,
	"book":     1,
	"user":     2,
}

func (QueryResolver) CreateReaction(ctx context.Context, args createReactionArgs) (bool, error) {
	userID := ctx.Value("userId").(int)

	// TODO: check symbol
	target := reactionMapping[args.Target]

	r := &model.Reaction{
		Symbol:   args.Symbol,
		Target:   target,
		TargetID: int(args.TargetID),
		Creator:  userID,
	}

	if err := r.Create(); err != nil {
		return false, err
	}
	return true, nil
}
