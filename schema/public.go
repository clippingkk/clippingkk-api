package schema

import (
	"context"
	"errors"

	"github.com/clippingkk/clippingkk-api/model"
)

type publicDataResponse struct {
	limit int
}

type publicArgs struct {
	limit *int32
}

func (_ *QueryResolver) Public(ctx context.Context, args publicArgs) (publicDataResponse, error) {

	limit := 8

	if args.limit != nil {
		limit = int(*args.limit)
	}

	if limit > 50 {
		return publicDataResponse{}, errors.New("query data failed")
	}

	res := publicDataResponse{
		limit: limit,
	}
	return res, nil
}

func (publicDataResponse) Users() ([]userResponse, error) {
	res := make([]userResponse, 0)

	users, err := model.FetchTopUsers(8)

	if err != nil {
		return res, err
	}

	for _, u := range users {
		res = append(res, userResponse{
			user: u,
		})
	}

	return res, nil
}

func (publicDataResponse) Books() ([]bookResponse, error) {
	res := make([]bookResponse, 0)
	books, err := model.FetchTopBooks(8)
	if err != nil {
		return res, err
	}

	for _, b := range books {
		res = append(res, bookResponse{
			doubanID: b.DoubanID,
			userID:   -1,
			limit:    0,
			offset:   0,
		})
	}

	return res, nil
}

func (p publicDataResponse) Clippings() ([]clippingResponse, error) {
	res := make([]clippingResponse, 0)
	cs, err := (&model.Clipping{}).FindRandom(p.limit)
	if err != nil {
		return res, err
	}

	for _, c := range cs {
		res = append(res, clippingResponse{
			clipping: c,
			limit:    3,
			lastID:   1 << 30,
		})
	}

	return res, nil
}
