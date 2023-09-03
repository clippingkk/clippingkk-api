package schema

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/reaction"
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

func (QueryResolver) CreateReaction(ctx context.Context, args createReactionArgs) (result bool, err error) {
	userID := ctx.Value("userId").(int)
	if userID == 0 {
		err = NewGraphQLHttpError(http.StatusUnauthorized, errors.New("Unauthorized"))
		return
	}

	// TODO: check symbol
	target := reactionMapping[args.Target]

	_, err = model.
		EntClient.
		Reaction.
		Create().
		SetSymbol(args.Symbol).
		SetTarget(target).
		SetTargetId(int(args.TargetID)).
		SetCreator(userID).
		Save(ctx)

	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}
	result = true
	return
}

type removeReactionArgs struct {
	Rid    int32
	Symbol *string
}

func (QueryResolver) RemoveReaction(ctx context.Context, args removeReactionArgs) (result bool, err error) {
	err = ensureLoggedIn(ctx)
	if err != nil {
		result = false
		return
	}
	result = true
	if args.Rid > int32(0) {
		err = model.
			EntClient.
			Reaction.
			DeleteOneID(int(args.Rid)).
			Exec(ctx)
		if err != nil {
			result = false
		}
		return
	}
	if args.Symbol != nil {
		userID := ctx.Value("userId").(int)
		_, err = model.
			EntClient.
			Reaction.
			Delete().
			Where(reaction.Symbol(*args.Symbol)).
			Where(reaction.Creator(userID)).
			Exec(ctx)
		if err != nil {
			result = false
		}
		return
	}
	result = false
	err = errors.New("params should be rid or symbol")
	return
}

type reactionResponse struct {
	reaction ent.Reaction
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
	return int32(r.reaction.TargetId)
}
func (r reactionResponse) CreatedAt() string {
	return r.reaction.CreatedAt.Format(time.RFC3339)
}
func (r reactionResponse) UpdatedAt() string {
	return r.reaction.UpdatedAt.Format(time.RFC3339)
}
