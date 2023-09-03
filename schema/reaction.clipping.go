package schema

import (
	"context"

	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/reaction"
	"github.com/clippingkk/clippingkk-api/model"
)

func (c clippingResponse) Reactions(ctx context.Context) (result []reactionResponse, err error) {
	reactions, err := model.
		EntClient.
		Reaction.
		Query().
		Where(reaction.Target(model.ReactionTargetClipping)).
		Where(reaction.TargetId(c.Clipping.ID)).
		All(ctx)

	if ent.IsNotFound(err) {
		return result, nil
	}

	if err != nil {
		return result, err
	}

	for _, reaction := range reactions {
		result = append(result, reactionResponse{
			reaction: *reaction,
		})
	}

	return result, nil
}

type reactionDataResponse struct {
	clippingID int
}

func (c clippingResponse) ReactionData() reactionDataResponse {
	return reactionDataResponse{
		clippingID: c.Clipping.ID,
	}
}

func (r reactionDataResponse) Count(ctx context.Context) (int32, error) {
	count, err := model.
		EntClient.
		Reaction.
		Query().
		Where(reaction.Target(model.ReactionTargetClipping)).
		Where(reaction.TargetId(r.clippingID)).
		Unique(true).
		Select(reaction.FieldSymbol).
		Count(ctx)
		// GroupBy(reaction.FieldSymbol).
		// Aggregate(ent.Count()).
		// Int(ctx)
	if err != nil {
		return 0, err
	}

	return int32(count), nil
}

type reactionSymbolCountResponse struct {
	clippingID int
	symbol     string
}

func (r reactionDataResponse) SymbolCounts(ctx context.Context) (result []reactionSymbolCountResponse, err error) {
	symbols, err := model.
		EntClient.
		Reaction.
		Query().
		Where(reaction.Target(model.ReactionTargetClipping)).
		Where(reaction.TargetId(r.clippingID)).
		Unique(true).
		Select(reaction.FieldSymbol).
		Strings(ctx)

	if err != nil {
		return
	}

	for _, s := range symbols {
		result = append(result, reactionSymbolCountResponse{
			clippingID: r.clippingID,
			symbol:     s,
		})
	}

	return
}

func (r reactionSymbolCountResponse) Symbol() string {
	return r.symbol
}

func (r reactionSymbolCountResponse) Count(ctx context.Context) (int32, error) {
	count, err := model.
		EntClient.
		Reaction.
		Query().
		Where(reaction.Symbol(r.symbol)).
		Where(reaction.Target(model.ReactionTargetClipping)).
		Where(reaction.TargetId(r.clippingID)).
		Count(ctx)

	if err != nil {
		return 0, err
	}
	return int32(count), nil
}
func (r reactionSymbolCountResponse) Done(ctx context.Context) (bool, error) {
	userID := ctx.Value("userId").(int)
	exist, err := model.
		EntClient.
		Reaction.
		Query().
		Where(reaction.Symbol(r.symbol)).
		Where(reaction.Target(model.ReactionTargetClipping)).
		Where(reaction.TargetId(r.clippingID)).
		Where(reaction.Creator(userID)).
		Exist(ctx)

	if err != nil {
		return false, err
	}
	return exist, nil
}

func (r reactionSymbolCountResponse) Recently(ctx context.Context) (result []reactionResponse, err error) {
	rs, err := model.
		EntClient.
		Reaction.
		Query().
		Where(reaction.Symbol(r.symbol)).
		Where(reaction.Target(model.ReactionTargetClipping)).
		Where(reaction.TargetId(r.clippingID)).
		Order(ent.Desc(reaction.FieldCreatedAt)).
		Limit(10).
		All(ctx)

	if err != nil {
		return
	}

	for _, rr := range rs {
		result = append(result, reactionResponse{
			reaction: *rr,
		})
	}
	return
}
