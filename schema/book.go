package schema

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/clipping"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/go-redis/redis/v8"
)

type book struct {
	offset int
}

var clippingService = model.NewClippingService()
var bookService = model.NewBookService()

func (b book) Homeless(ctx context.Context) (*[]string, error) {
	if !isAdmin(ctx) {
		return nil, NewGraphQLHttpError(http.StatusForbidden, errors.New("not admin"))
	}

	result, err := clippingService.HomelessBooks(ctx, 50, b.offset)

	return &result, err
}

type bookSyncMutationPayload struct {
	Title    string
	DoubanID string
}

type emptyPayload struct{}

func isAdmin(ctx context.Context) bool {
	userid := ctx.Value("userId").(int)
	if config.IsDev {
		return userid == int(2)
	}
	return userid == int(1)
}

type booksArgs struct {
	UID        *int32
	Pagination paginationLegacy
}

type bookResponse struct {
	doubanID string
	userID   int
	limit    int
	offset   int
	visible  *bool
}

type bookArgs struct {
	ID         int32
	Pagination *paginationLegacy
	UID        *int32
}

func (QueryResolver) Book(ctx context.Context, args bookArgs) (bookResponse, error) {
	res := bookResponse{}
	userID := ctx.Value("userId").(int)
	if args.Pagination == nil {
		return res, NewGraphQLHttpError(http.StatusBadRequest, errors.New("params must be setted"))
	}

	id := strconv.Itoa(int(args.ID))

	res.userID = userID
	if args.UID != nil {
		res.userID = int(*args.UID)
		truth := true
		res.visible = &truth
	}

	res.doubanID = id
	res.limit = int(args.Pagination.Limit)
	res.offset = int(args.Pagination.Offset)
	return res, nil
}

func getBooksZSetKey(uid int) string {
	return fmt.Sprintf("app:%d:books", uid)
}

func (QueryResolver) Books(ctx context.Context, args booksArgs) (result []bookResponse, err error) {
	userID := ctx.Value("userId").(int)

	if args.UID != nil {
		userID = int(*args.UID)
	}
	var allDoubanIDs []string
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
			return result, err
		}
		// early return
		if len(bookIdsWithLastTime) == 0 {
			return result, nil
		}
		sort.Slice(bookIdsWithLastTime, func(i, j int) bool {
			return bookIdsWithLastTime[i].LastAt.After(bookIdsWithLastTime[j].LastAt)
		})
		var zset []*redis.Z
		for _, x := range bookIdsWithLastTime {
			allDoubanIDs = append(allDoubanIDs, x.BookID)
			zset = append(zset, &redis.Z{
				Score:  float64(x.LastAt.Unix()),
				Member: x.BookID,
			})
		}

		err = db.Redis.ZAdd(ctx, cachedKey, zset...).Err()
		if err != nil {
			err = NewGraphQLHttpError(http.StatusInternalServerError, err)
			return result, err
		}
	}

	if len(allDoubanIDs) >= 0 {
		maxIndex := int(args.Pagination.Offset) + int(args.Pagination.Limit)
		if int(args.Pagination.Offset) > len(allDoubanIDs) {
			return
		}

		// out of range
		if maxIndex > len(allDoubanIDs) {
			maxIndex = len(allDoubanIDs)
		}

		allDoubanIDs = allDoubanIDs[args.Pagination.Offset:maxIndex]
	}

	for _, id := range allDoubanIDs {
		result = append(result, bookResponse{
			doubanID: id,
			userID:   userID,
			limit:    5,
			offset:   0,
		})
	}

	return result, nil
}

func (b bookResponse) DoubanID() string {
	return b.doubanID
}

func (b bookResponse) ClippingsCount(ctx context.Context) (int32, error) {
	count, err := model.FetchClippingsCountByBook(ctx, b.userID, b.doubanID, b.visible)

	if err != nil {
		return 0, NewGraphQLHttpError(http.StatusInternalServerError, err)
	}

	return int32(count), nil
}

func (b bookResponse) StartReadingAt(ctx context.Context) (string, error) {
	c, err := model.
		EntClient.
		Clipping.
		Query().
		Where(clipping.BookId(b.doubanID)).
		Where(clipping.CreatedBy(b.userID)).
		Order(ent.Asc(clipping.FieldCreatedAt)).
		First(ctx)

	if err != nil && !ent.IsNotFound(err) {
		return "", NewGraphQLHttpError(http.StatusInternalServerError, err)
	}

	if err != nil {
		return "", nil
	}

	return c.CreatedAt.Format(time.RFC3339), nil
}
func (b bookResponse) LastReadingAt(ctx context.Context) (string, error) {
	c, err := model.
		EntClient.
		Clipping.
		Query().
		Where(clipping.BookId(b.doubanID)).
		Where(clipping.CreatedBy(b.userID)).
		Order(ent.Desc(clipping.FieldCreatedAt)).
		First(ctx)

	if err != nil && !ent.IsNotFound(err) {
		return "", NewGraphQLHttpError(http.StatusInternalServerError, err)
	}

	if err != nil {
		return "", nil
	}

	return c.CreatedAt.Format(time.RFC3339), nil
}
func (b bookResponse) IsLastReadingBook(ctx context.Context) (bool, error) {
	lastBookIDs, err := model.EntClient.Clipping.Query().
		Where(clipping.CreatedBy(b.userID)).
		Order(ent.Desc(clipping.FieldCreatedAt)).
		Limit(1).
		Select(clipping.FieldBookId).
		Strings(ctx)

	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return false, err
	}

	if len(lastBookIDs) != 1 {
		return false, nil
	}

	return b.doubanID == lastBookIDs[0], nil
}

func (b bookResponse) Clippings(ctx context.Context) ([]clippingResponse, error) {
	res := make([]clippingResponse, 0)

	clippings, err := model.FetchClippingsByBook(ctx, b.userID, b.doubanID, b.limit, b.offset, b.visible)

	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return res, err
	}

	for _, c := range clippings {
		res = append(res, clippingResponse{
			Clipping: c,
		})
	}

	return res, nil
}

func (b bookResponse) Randoms(ctx context.Context) ([]clippingResponse, error) {
	resp, err := b.Clippings(ctx)

	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return resp, err
	}

	totalLength := len(resp)

	if totalLength < 3 {
		return resp, err
	}

	result := make([]clippingResponse, 3)

	for i := 0; i < 3; i++ {
		theOne := resp[rand.Intn(len(resp))]
		// TODO: 过滤重复的值
		result[i] = theOne
	}

	return result, nil
}

func (QueryResolver) SyncHomelessBook(ctx context.Context, args bookSyncMutationPayload) (bool, error) {
	if !isAdmin(ctx) {
		return false, NewGraphQLHttpError(http.StatusForbidden, errors.New("not admin"))
	}

	err := clippingService.AssocClippingsWithBook(ctx, args.DoubanID, args.Title, int(-1))
	return true, err
}

// SyncBooksImage
// 更新书籍首页图片
func (QueryResolver) SyncBooksImage(ctx context.Context) (*[]string, error) {
	if !isAdmin(ctx) {
		return nil, NewGraphQLHttpError(http.StatusForbidden, errors.New("not admin"))
	}

	books, err := bookService.GetNoImages()

	if err != nil {
		return nil, err
	}

	for _, b := range books {
		if _, err := worker.WorkerProducer.Enqueue(worker.UPDATE_BOOK_INFO, "Add", b); err != nil {
			err = NewGraphQLHttpError(http.StatusInternalServerError, err)
			return nil, err
		}
	}

	return &books, nil
}
