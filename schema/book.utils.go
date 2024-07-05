package schema

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"time"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/redis/go-redis/v9"
)

func getBooksZSetKey(uid int) string {
	return fmt.Sprintf("app:%d:books", uid)
}

func getLatestReadingBooks(ctx context.Context, userID int, pagination paginationLegacy) (allDoubanIDs []string, err error) {
	// read from redis zset
	cachedKey := getBooksZSetKey(userID)
	allDoubanIDs, err = db.Redis.ZRevRange(ctx, cachedKey, 0, -1).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}
	if len(allDoubanIDs) == 0 {
		bookIdsWithLastTime, err := model.FetchBookIDWithLastTimeBy(
			userID,
			time.Time{},
			time.Time{},
		)
		if err != nil {
			err = NewGraphQLHttpError(http.StatusInternalServerError, err)
			return allDoubanIDs, err
		}
		// early return
		if len(bookIdsWithLastTime) == 0 {
			return allDoubanIDs, err
		}
		sort.Slice(bookIdsWithLastTime, func(i, j int) bool {
			return bookIdsWithLastTime[i].LastAt.After(bookIdsWithLastTime[j].LastAt)
		})
		var zset []redis.Z
		for _, x := range bookIdsWithLastTime {
			allDoubanIDs = append(allDoubanIDs, x.BookID)
			zset = append(zset, redis.Z{
				Score:  float64(x.LastAt.Unix()),
				Member: x.BookID,
			})
		}

		err = db.Redis.ZAdd(ctx, cachedKey, zset...).Err()
		if err != nil {
			err = NewGraphQLHttpError(http.StatusInternalServerError, err)
			return allDoubanIDs, err
		}
	}

	if len(allDoubanIDs) >= 0 {
		maxIndex := int(pagination.Offset) + int(pagination.Limit)
		if int(pagination.Offset) > len(allDoubanIDs) {
			return
		}

		// out of range
		if maxIndex > len(allDoubanIDs) {
			maxIndex = len(allDoubanIDs)
		}

		allDoubanIDs = allDoubanIDs[pagination.Offset:maxIndex]
	}
	return
}
