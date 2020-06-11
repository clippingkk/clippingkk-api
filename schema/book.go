package schema

import (
	"context"
	"database/sql"
	"errors"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/jrallison/go-workers"
)

type book struct {
	offset int
}

var clippingService = model.NewClippingService()
var bookService = model.NewBookService()

func (b book) Homeless() (*[]string, error) {
	// fetch homeless data
	result, err := clippingService.HomelessBooks(b.offset)

	return &result, err
}

type bookSyncMutationPayload struct {
	Title    string
	DoubanID string
}

func (_ *QueryResolver) SyncHomelessBook(ctx context.Context, args bookSyncMutationPayload) (*bool, error) {
	result := true
	book, err := bookService.Search(args.DoubanID)
	if err == nil {
		// update db with book id
		if exp := clippingService.AssocClippingsWithBook(book.DoubanID, args.Title, int64(-1)); exp != nil {
			result = false
			return &result, err
		}
		return &result, nil
	}

	if !errors.Is(err, sql.ErrNoRows) {
		result = false
		return &result, err
	}

	// fetch book from douban
	dbBook, raw, exp := bookService.Load(args.DoubanID)

	if exp != nil {
		result = false
		return &result, exp
	}

	// 保存图书信息
	if _, err := bookService.Save(dbBook, raw); err != nil {
		result = false
		return &result, err
	}

	if !config.IsDev {
		// update image
		if _, err := workers.Enqueue(worker.UPDATE_BOOK_INFO, "Add", dbBook.ID); err != nil {
			result = false
			return &result, err
		}
	}

	if exp := clippingService.AssocClippingsWithBook(dbBook.ID, args.Title, int64(-1)); exp != nil {
		result = false
		return &result, err
	}

	return &result, nil
}
