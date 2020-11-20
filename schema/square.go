package schema

import (
	"context"

	"github.com/clippingkk/clippingkk-api/model"
)

func (_ *QueryResolver) FeaturedClippings(ctx context.Context, args featuredClippingsArgs) ([]clippingResponse, error) {
	res := make([]clippingResponse, 0)
	// userID := ctx.Value("userId").(int)

	lastID := 1 << 30

	if args.Pagination.LastID != nil {
		lastID = int(*args.Pagination.LastID)
	}

	result, err := (&model.Clipping{}).LoadAllByPagination(int(args.Pagination.Limit), lastID)

	if err != nil {
		return res, err
	}

	for _, v := range result {
		res = append(res, clippingResponse{
			clipping: v,
		})
	}

	return res, nil
}
