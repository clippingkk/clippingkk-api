package handler

import (
	"database/sql"
	"net/http"

	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/getsentry/raven-go"
	"github.com/jrallison/go-workers"
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/mvc"
	"github.com/sirupsen/logrus"
)

type BookHandler struct {
	Ctx iris.Context

	UserService     model.UserService
	ClippingService model.ClippingService
	BookService     model.BookService
	MailService     model.MailService
}

func (b *BookHandler) GetClippingsBy(id model.UserID, doubanID string) mvc.Response {
	take, _ := b.Ctx.URLParamInt("take")
	from, _ := b.Ctx.URLParamInt("from")

	clippings, err := b.ClippingService.ClippingsByBook(doubanID, id, take, from)
	if err != nil {
		return mvc.Response{
			Code:   http.StatusInternalServerError,
			Object: NewJSONOutput(http.StatusInternalServerError, err, nil),
		}
	}
	return mvc.Response{
		Code:   http.StatusOK,
		Object: NewJSONOutput(http.StatusOK, nil, clippings),
	}
}

type bookUpdateInput struct {
	DoubanBookId string `json:"bookId"`
}

// PutClippingsBy 目前仅可更新 book id， 还不能更新 clipping content or others
func (b *BookHandler) PutClippingsBy(uid int64) mvc.Response {
	clippingID, err := b.Ctx.Params().GetInt64("param1")
	if err != nil {
		return mvc.Response{
			Code:   http.StatusBadRequest,
			Object: NewJSONOutput(http.StatusBadRequest, err, nil),
		}
	}

	var input bookUpdateInput
	if err := b.Ctx.ReadJSON(&input); err != nil {
		return mvc.Response{
			Code:   http.StatusBadRequest,
			Object: NewJSONOutput(http.StatusBadRequest, err, nil),
		}
	}

	logrus.Println(clippingID)

	clipping := &model.Clipping{
		ID: clippingID,
	}
	if err := b.ClippingService.Load(clipping); err != nil {
		if err == sql.ErrNoRows {
			return mvc.Response{
				Code:   http.StatusNotFound,
				Object: NewJSONOutput(http.StatusNotFound, err, nil),
			}
		}
		return mvc.Response{
			Code:   http.StatusInternalServerError,
			Object: NewJSONOutput(http.StatusInternalServerError, err, nil),
		}
	}

	book, err := b.BookService.Search(input.DoubanBookId)

	// 在书集中找到了，只需要连接两者即可
	if err == nil {
		if exp := b.ClippingService.AssocClippingsWithBook(book.DoubanID, clipping.Title, uid); exp != nil {
			return mvc.Response{
				Code:   http.StatusInternalServerError,
				Object: NewJSONOutput(http.StatusInternalServerError, err, nil),
			}
		}
		return mvc.Response{
			Code:   http.StatusOK,
			Object: NewJSONOutput(http.StatusOK, nil, successResponse{Success: true}),
		}
	}

	// 不是没找到书，而是其他错误，可能需要报错出来
	if err != sql.ErrNoRows {
		return mvc.Response{
			Code:   http.StatusInternalServerError,
			Object: NewJSONOutput(http.StatusInternalServerError, err, nil),
		}
	}

	// 书集合中没有内容，需要从 douban 拉数据, 然后塞进表里
	dbBook, raw, exp := b.BookService.Load(input.DoubanBookId)

	if exp != nil {
		raven.CaptureErrorAndWait(exp, nil)
		return mvc.Response{
			Code:   http.StatusInternalServerError,
			Object: NewJSONOutput(http.StatusInternalServerError, exp, nil),
		}
	}

	// 保存图书信息
	if _, err := b.BookService.Save(dbBook, raw); err != nil {
		raven.CaptureErrorAndWait(err, nil)
		return mvc.Response{
			Code:   http.StatusInternalServerError,
			Object: NewJSONOutput(http.StatusInternalServerError, err, nil),
		}
	}

	logrus.Println("book id will update", dbBook.ID)
	if _, err := workers.Enqueue(worker.UPDATE_BOOK_INFO, "Add", dbBook.ID); err != nil {
		raven.CaptureErrorAndWait(err, nil)
		return mvc.Response{
			Code:   http.StatusInternalServerError,
			Object: NewJSONOutput(http.StatusInternalServerError, err, nil),
		}
	}

	if exp := b.ClippingService.AssocClippingsWithBook(dbBook.ID, clipping.Title, uid); exp != nil {
		return mvc.Response{
			Code:   http.StatusInternalServerError,
			Object: NewJSONOutput(http.StatusInternalServerError, exp, nil),
		}
	}

	return mvc.Response{
		Code:   http.StatusOK,
		Object: NewJSONOutput(http.StatusOK, nil, successResponse{Success: true}),
	}
}

type postFetchBooksPayload struct {
	Titles []string `json:"titles"`
}

func (b *BookHandler) PostFetch() mvc.Response {
	var input postFetchBooksPayload
	if err := b.Ctx.ReadJSON(&input); err != nil {
		return mvc.Response{
			Code:   http.StatusBadRequest,
			Object: NewJSONOutput(http.StatusBadRequest, err, nil),
		}
	}
	for _, title := range input.Titles {
		workers.Enqueue(worker.UPDATE_CLIPPINGS_BOOKS, "Add", title)
	}

	return mvc.Response{
		Code:   http.StatusCreated,
		Object: NewJSONOutput(http.StatusCreated, nil, successResponse{Success: true}),
	}
}
