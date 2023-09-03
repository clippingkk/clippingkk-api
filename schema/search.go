package schema

import (
	"context"
	"errors"
	"net/http"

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

func (QueryResolver) Search(ctx context.Context, args searchArgs) (resp searchResponse, err error) {
	userID := ctx.Value("userId").(int)

	// 未登录
	if userID == 0 {
		err = NewGraphQLHttpError(http.StatusUnauthorized, errors.New("Unauthorized"))
		return
	}

	// TODO: respect args later
	cs, err := (&model.Clipping{}).FindContentLike(ctx, args.Query, userID)

	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}

	resp.clippings = cs

	us, err := (&model.User{}).FindNameLike(args.Query)
	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}
	resp.users = us
	return
}

func (s searchResponse) Clippings() ([]clippingResponse, error) {
	result := make([]clippingResponse, len(s.clippings))
	if len(s.clippings) == 0 {
		return result, nil
	}

	for i, c := range s.clippings {
		result[i] = clippingResponse{
			Clipping: c,
			LastID:   0,
			Limit:    0,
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
