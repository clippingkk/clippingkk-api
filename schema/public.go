package schema

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/clipping"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/go-redis/cache/v9"
)

type publicDataResponse struct {
	limit int
}

type publicArgs struct {
	Limit *int32
}

func (QueryResolver) Public(ctx context.Context, args publicArgs) (publicDataResponse, error) {

	limit := 8

	if args.Limit != nil {
		limit = int(*args.Limit)
	}

	if limit > 50 {
		return publicDataResponse{}, errors.New("query data failed")
	}

	res := publicDataResponse{
		limit: limit,
	}
	return res, nil
}

func (p publicDataResponse) Users(ctx context.Context) ([]userResponse, error) {
	res := make([]userResponse, 0)

	users, err := model.FetchTopUsers(ctx, p.limit)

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

func (p publicDataResponse) Books(ctx context.Context) ([]bookResponse, error) {
	res := make([]bookResponse, 0)
	books, err := model.FetchTopBooks(ctx, p.limit)
	if err != nil {
		return res, err
	}

	for _, b := range books {
		res = append(res, bookResponse{
			doubanID: b,
			userID:   -1,
			limit:    0,
			offset:   0,
		})
	}

	return res, nil
}

func (p publicDataResponse) Clippings(ctx context.Context) ([]clippingResponse, error) {
	var res []clippingResponse

	cacheKey := fmt.Sprintf("public:top:clippings:%d", p.limit)

	err := db.Cache.Get(ctx, cacheKey, &res)
	if err == nil {
		return res, err
	}
	if !errors.Is(err, cache.ErrCacheMiss) {
		return res, err
	}
	// 忽略 cache miss
	err = nil

	cs, err := model.
		EntClient.
		Clipping.
		Query().
		Order(ent.Desc(clipping.FieldID)).
		Limit(100).
		All(ctx)

	if err != nil {
		return res, err
	}

	indexList := make([]int, 0)

	if len(cs) >= p.limit {
		for len(indexList) < p.limit {
			idx := rand.Intn(len(cs))
			found := false
			for _, v := range indexList {
				if v == idx {
					found = true
					break
				}
			}
			if !found {
				indexList = append(indexList, idx)
			}
		}
	} else {
		for i := range cs {
			indexList = append(indexList, i)
		}
	}

	for _, idx := range indexList {
		c := &model.Clipping{}
		c.From(cs[idx])
		res = append(res, clippingResponse{
			Clipping: *c,
			Limit:    3,
			LastID:   1 << 30,
		})
	}

	db.Cache.Set(&cache.Item{
		Ctx:   ctx,
		Key:   cacheKey,
		Value: res,
		TTL:   time.Minute * 15,
	})
	return res, nil
}
