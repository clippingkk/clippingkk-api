package schema

import (
	"context"
	"fmt"
	"time"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/go-redis/cache/v9"
	"github.com/sirupsen/logrus"
)

type reportYearlyResponse struct {
	user *model.User
	year int
}

type reportYearlyArgs struct {
	Year   int32
	Uid    int32
	Domain *string
}

func (QueryResolver) ReportYearly(ctx context.Context, args reportYearlyArgs) (result reportYearlyResponse, err error) {
	user := &model.User{
		ID: int(args.Uid),
	}

	if args.Domain != nil {
		user.Domain = *args.Domain
		err = user.FetchByDomain()
	} else {
		err = user.FetchByID()
	}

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

func (r reportYearlyResponse) booksCacheKey(start, end time.Time) string {
	return fmt.Sprintf("cache:report:yearly:%d:%d:%d", r.user.ID, start.Year(), end.Year())
}

func (r reportYearlyResponse) Books(ctx context.Context) ([]bookResponse, error) {
	start := time.Date(r.year, 0, 0, 0, 0, 0, 0, time.UTC)
	end := time.Date(r.year+1, 0, 0, 0, 0, 0, 0, time.UTC)
	var bookIDs []string
	if err := db.Cache.Get(ctx, r.booksCacheKey(start, end), &bookIDs); err != nil {
		realBookIDs, err := r.user.ReportBookList(start, end)
		if err != nil {
			return nil, err
		}

		// 塞到 cache 里
		if err := db.Cache.Set(&cache.Item{
			Ctx:   ctx,
			Key:   r.booksCacheKey(start, end),
			Value: realBookIDs,
			TTL:   time.Minute * 10,
		}); err != nil {
			logrus.Errorln(err)
		}
		bookIDs = realBookIDs
	}

	result := make([]bookResponse, len(bookIDs))

	for i, b := range bookIDs {
		result[i] = bookResponse{
			doubanID: b,
			userID:   r.user.ID,
			limit:    10,
			offset:   0,
		}
	}

	return result, nil
}
