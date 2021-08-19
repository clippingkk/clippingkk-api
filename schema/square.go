package schema

import (
	"context"
	"errors"

	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/clipping"
	"github.com/clippingkk/clippingkk-api/model"
)

func (QueryResolver) FeaturedClippings(ctx context.Context, args featuredClippingsArgs) (res []clippingResponse, err error) {
	limit := int(args.Pagination.Limit)

	if limit > 30 {
		err = errors.New("limit is invalid")
		return
	}

	lastID := 1 << 30

	if args.Pagination.LastID != nil {
		lastID = int(*args.Pagination.LastID)
	}

	result, err := model.EntClient.Clipping.
		Query().
		Where(clipping.IDLTE(lastID)).
		Where(clipping.Visible(true)).
		Order(ent.Desc(clipping.FieldID)).
		Limit(limit).
		All(ctx)

	if err != nil {
		return res, err
	}

	for _, v := range result {
		vv := &model.Clipping{}
		vv.From(v)

		res = append(res, clippingResponse{
			clipping: *vv,
		})
	}

	return res, nil
}
