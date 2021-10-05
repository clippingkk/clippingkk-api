package schema

import (
	"context"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/ent/clipping"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/go-redis/cache/v8"
)

type userAnalysisTimelineRowResponse struct {
	ReadingBookDoubanID int
	BookClippingCount   int
	ReadingStartAt      time.Time
	LastReadingAt       time.Time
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
		Where(func(s *sql.Selector) {
			s.Where(sql.Expr("%s BETWEEN "))
		}).
		GroupBy(clipping.FieldBookId).
		Strings(ctx)
	if err != nil {
		return
	}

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
