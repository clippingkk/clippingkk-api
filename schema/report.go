package schema

import (
	"context"
	"time"

	"github.com/clippingkk/clippingkk-api/model"
)

type reportYearlyResponse struct {
	user *model.User
	year int
}

type reportYearlyArgs struct {
	Year int32
	Uid  int32
}

func (QueryResolver) ReportYearly(ctx context.Context, args reportYearlyArgs) (reportYearlyResponse, error) {
	user := &model.User{
		ID: int(args.Uid),
	}

	result := reportYearlyResponse{}

	err := user.FetchByID()

	if err != nil {
		return result, err
	}

	result.user = user
	result.year = int(args.Year)
	return result, nil
}

func (r reportYearlyResponse) User() userResponse {
	return userResponse{
		user:          *r.user,
		requestUserID: -1,
	}
}

func (r reportYearlyResponse) Books() ([]bookResponse, error) {
	start := time.Date(r.year, 0, 0, 0, 0, 0, 0, time.UTC)
	end := time.Date(r.year+1, 0, 0, 0, 0, 0, 0, time.UTC)
	bookIDs, err := r.user.ReportBookList(start, end)

	if err != nil {
		return nil, err
	}

	result := make([]bookResponse, len(bookIDs))

	for i, b := range bookIDs {
		result[i] = bookResponse{
			doubanID: b,
			userID:   r.user.ID,
			limit:    0,
			offset:   0,
		}
	}

	return result, nil
}
