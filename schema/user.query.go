package schema

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/ent/clipping"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/go-redis/cache/v8"
	"github.com/sirupsen/logrus"
)

type userAnalysisTimelineRowResponse struct {
	readingBookDoubanID int
	bookClippingCount   int
	readingStartAt      time.Time
	lastReadingAt       time.Time
}

func (u userAnalysis) TimelineLastYear(ctx context.Context) (result []userAnalysisTimelineRowResponse, err error) {
	cacheKey := fmt.Sprintf("app:%d:analysis", u.user.ID)
	db.Cache.Get(ctx, cacheKey, &result)
	if len(result) > 0 {
		return
	}

	bookIDs, err := model.
		EntClient.
		Clipping.
		Query().
		Where(clipping.BookIdNotIn("", "0")).
		// TODO:
		// created_at between now() - interval '2 year' and now()
		// Where(func(s *sql.Selector) {
		// 	s.Where(sql.Expr("%s BETWEEN %s"))
		// }).
		GroupBy(clipping.FieldBookId).
		Strings(ctx)
	if err != nil {
		return
	}

	logrus.Println(bookIDs)
	// TODO:
	// get the first and last clipping of book
	// and put into result

	go db.Cache.Set(&cache.Item{
		Ctx:   ctx,
		Key:   cacheKey,
		Value: result,
		TTL:   time.Hour * 24,
	})
	return
}

func (u userAnalysisTimelineRowResponse) BookDoubanID() string {
	return strconv.Itoa(u.readingBookDoubanID)
}
func (u userAnalysisTimelineRowResponse) ClippingsCount() int32 {
	return int32(u.bookClippingCount)
}
func (u userAnalysisTimelineRowResponse) StartAt() string {
	return u.readingStartAt.Format(time.RFC3339)
}
func (u userAnalysisTimelineRowResponse) LastAt() string {
	return u.lastReadingAt.Format(time.RFC3339)
}
