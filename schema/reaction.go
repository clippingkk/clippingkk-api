package schema

import (
	"context"
	"errors"
	"time"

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
	if userID == 0 {
		return false, errors.New("login required")
	}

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

type removeReactionArgs struct {
	Rid int32
}

func (QueryResolver) RemoveReaction(ctx context.Context, args removeReactionArgs) (bool, error) {
	r := &model.Reaction{
		ID: int(args.Rid),
	}
	userID := ctx.Value("userId").(int)
	if userID == 0 {
		return false, errors.New("login required")
	}

	if err := r.Dismiss(r.ID, userID); err != nil {
		return false, err
	}
	return true, nil
}

type reactionResponse struct {
	reaction model.Reaction
}

func (r reactionResponse) ID() int32 {
	return int32(r.reaction.ID)
}
func (r reactionResponse) Symbol() string {
	return r.reaction.Symbol
}
func (r reactionResponse) Creator(ctx context.Context) (userResponse, error) {
	user := &model.User{
		ID: r.reaction.Creator,
	}
	if err := user.LoadByID(user.ID); err != nil {
		return userResponse{}, err
	}

	return userResponse{
		user:          *user,
		requestUserID: -1,
	}, nil
}
func (r reactionResponse) Target() string {
	for k, v := range reactionMapping {
		if v == r.reaction.Target {
			return k
		}
	}
	return "unknown"
}
func (r reactionResponse) TargetID() int32 {
	return int32(r.reaction.TargetID)
}
func (r reactionResponse) CreatedAt() string {
	return r.reaction.CreatedAt.Format(time.RFC3339)
}
func (r reactionResponse) UpdatedAt() string {
	return r.reaction.UpdatedAt.Format(time.RFC3339)
}
