package schema

import (
	"context"
	"errors"

	"github.com/clippingkk/clippingkk-api/model"
)

type searchArgs struct {
	Query string
	Type  *string
	Scope *string
}

type searchResponse struct {
	clippings []model.Clipping
	users     []model.User
}

func (QueryResolver) Search(ctx context.Context, args searchArgs) (searchResponse, error) {
	userID := ctx.Value("userId").(int)
	resp := searchResponse{}

	// 未登录
	if userID == 0 {
		return resp, errors.New("unauthorized")
	}

	// TODO: respect args later
	cs, err := (&model.Clipping{}).FindContentLike(ctx, args.Query, userID)

	if err != nil {
		return resp, err
	}

	resp.clippings = cs

	us, err := (&model.User{}).FindNameLike(args.Query)
	if err != nil {
		return resp, err
	}
	resp.users = us

	return resp, nil
}

func (s searchResponse) Clippings() ([]clippingResponse, error) {
	result := make([]clippingResponse, len(s.clippings))
	if len(s.clippings) == 0 {
		return result, nil
	}

	for i, c := range s.clippings {
		result[i] = clippingResponse{
			clipping: c,
			lastID:   0,
			limit:    0,
		}
	}

	return result, nil
}

func (s searchResponse) Users(ctx context.Context) ([]userResponse, error) {
	result := make([]userResponse, len(s.users))
	userID := ctx.Value("userId").(int)

	for i, u := range s.users {
		result[i] = userResponse{
			user:          u,
			requestUserID: userID,
		}
	}

	return result, nil
}
