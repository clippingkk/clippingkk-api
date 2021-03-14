package schema

import (
	"context"
	"errors"
	"math/rand"
	"strconv"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/worker"
)

type book struct {
	offset int
}

var clippingService = model.NewClippingService()
var bookService = model.NewBookService()

func (b book) Homeless(ctx context.Context) (*[]string, error) {
	if !isAdmin(ctx) {
		return nil, errors.New("not admin")
	}

	result, err := clippingService.HomelessBooks(50, b.offset)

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
	Pagination *paginationLegacy
}

type bookResponse struct {
	doubanID string
	userID   int
	limit    int
	offset   int
}

type bookArgs struct {
	ID         int32
	Pagination *paginationLegacy
}

func (QueryResolver) Book(ctx context.Context, args bookArgs) (bookResponse, error) {
	res := bookResponse{}
	userID := ctx.Value("userId").(int)
	if args.Pagination == nil {
		return res, errors.New("params must be setted")
	}

	id := strconv.Itoa(int(args.ID))

	res.doubanID = id
	res.userID = userID
	res.limit = int(args.Pagination.Limit)
	res.offset = int(args.Pagination.Offset)
	return res, nil

}
func (_ *QueryResolver) Books(ctx context.Context, args booksArgs) ([]bookResponse, error) {
	result := make([]bookResponse, 0)

	if args.Pagination == nil {
		return result, errors.New("params must be setted")
	}

	userID := ctx.Value("userId").(int)
	doubanIDs, err := model.FetchBookIDBy(userID, int(args.Pagination.Limit), int(args.Pagination.Offset))

	if err != nil {
		return result, err
	}

	for _, id := range doubanIDs {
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

func (b bookResponse) ClippingsCount() (int32, error) {
	count, err := model.FetchClippingsCountByBook(b.userID, b.doubanID, nil)

	if err != nil {
		return 0, err
	}

	return int32(count), nil
}

func (b bookResponse) Clippings() ([]clippingResponse, error) {
	res := make([]clippingResponse, 0)

	clippings, err := model.FetchClippingsByBook(b.userID, b.doubanID, b.limit, b.offset, nil)

	if err != nil {
		return res, err
	}

	for _, c := range clippings {
		res = append(res, clippingResponse{
			clipping: c,
		})
	}

	return res, nil
}

func (b bookResponse) Randoms() ([]clippingResponse, error) {
	resp, err := b.Clippings()

	if err != nil {
		return resp, err
	}

	totalLength := len(resp)

	if totalLength < 3 {
		return resp, err
	}

	result := make([]clippingResponse, 3)

	for i := 0; i < len(resp); i++ {
		theOne := resp[rand.Intn(len(resp))]
		// TODO: 过滤重复的值

		result[i] = theOne
	}

	return result, nil
}

func (_ *QueryResolver) SyncHomelessBook(ctx context.Context, args bookSyncMutationPayload) (bool, error) {
	if !isAdmin(ctx) {
		return false, errors.New("not admin")
	}

	err := clippingService.AssocClippingsWithBook(args.DoubanID, args.Title, int(-1))
	return true, err
}

// SyncBooksImage
// 更新书籍首页图片
func (_ *QueryResolver) SyncBooksImage(ctx context.Context) (*[]string, error) {
	if !isAdmin(ctx) {
		return nil, errors.New("not admin")
	}

	books, err := bookService.GetNoImages()

	if err != nil {
		return nil, err
	}

	for _, b := range books {
		if _, err := worker.WorkerProducer.Enqueue(worker.UPDATE_BOOK_INFO, "Add", b); err != nil {
			return nil, err
		}
	}

	return &books, nil
}
