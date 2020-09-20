package schema

import (
	"github.com/clippingkk/clippingkk-api/model"
)

type publicDataResponse struct {
	users []model.User
	books []model.Book
}

func (_ *QueryResolver) Public() (publicDataResponse, error) {
	res := publicDataResponse{}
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
