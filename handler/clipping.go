package handler

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/bsm/redislock"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/jrallison/go-workers"
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/mvc"
	"github.com/sirupsen/logrus"
)

type ClippingHandler struct {
	Ctx             iris.Context
	ClippingService model.ClippingService
	UserService     model.UserService
	BookService     model.BookService
}

// GetByUser will return clippings that created by the user
func (h *ClippingHandler) GetClippingsBy(uid model.UserID) mvc.Response {
	take, _ := h.Ctx.URLParamInt("take")
	from, _ := h.Ctx.URLParamInt("from")

	clippings, err := h.UserService.Clippings(uid, take, from)

	if err != nil {
		return mvc.Response{
			Code:   http.StatusBadRequest,
			Object: NewJSONOutput(http.StatusBadRequest, err, nil),
		}
	}
	return mvc.Response{
		Code:   http.StatusOK,
		Object: NewJSONOutput(http.StatusOK, nil, clippings),
	}
}

// TODO: GetBookBy change url to douban book like
func (h *ClippingHandler) GetBookBy(doubanID string) mvc.Response {
	book, err := h.BookService.Search(doubanID)
	if err != nil {
		return mvc.Response{
			Code:   http.StatusNotFound,
			Object: NewJSONOutput(http.StatusNotFound, err, nil),
		}
	}

	return mvc.Response{
		Code:   http.StatusOK,
		Object: NewJSONOutput(http.StatusOK, nil, book),
	}
}

func (h *ClippingHandler) GetBy(id model.ClippingID) mvc.Response {
	cid, err := h.Ctx.Params().GetInt64("param1")
	if err != nil {
		return mvc.Response{
			Code:   http.StatusBadRequest,
			Object: NewJSONOutput(http.StatusBadRequest, err, nil),
		}
	}

	clipping := &model.Clipping{
		ID: cid,
	}
	if err := h.ClippingService.Load(clipping); err != nil {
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
	return mvc.Response{
		Code:   http.StatusOK,
		Object: NewJSONOutput(http.StatusOK, nil, clipping),
	}
}

type localClippingItem struct {
	Title     string `json:"title" validate:"required,max=255,min=2"`
	Content   string `json:"content" validate:"required,max=255,min=2"`
	BookID    string `json:"bookId" validate:"required,max=255,min=2"`
	PageAt    string `json:"pageAt" validate:"required,max=255,min=2"`
	CreatedAt string `json:"createdAt" validate:"required,max=255,min=2"`
}

func (h *ClippingHandler) PostCreate(jwtUid model.UserID) mvc.Response {
	var clippingItem localClippingItem

	if err := h.Ctx.ReadJSON(&clippingItem); err != nil {
		return mvc.Response{
			Code:   http.StatusBadRequest,
			Object: NewJSONOutput(http.StatusBadRequest, err, nil),
		}
	}

	if err := validate.Struct(clippingItem); err != nil {
		return mvc.Response{
			Code:   http.StatusBadRequest,
			Object: NewJSONOutput(http.StatusBadRequest, err, nil),
		}
	}

	createdAt, err := time.Parse("2019-02-01T15:37:26.824Z", clippingItem.CreatedAt)
	if err != nil {
		logrus.Println("parse time error", err)
		createdAt = time.Now()
	}

	clipping := &model.Clipping{
		Title:     clippingItem.Title,
		Content:   clippingItem.Content,
		BookID:    clippingItem.BookID,
		PageAt:    clippingItem.PageAt,
		CreatedBy: jwtUid,
		CreatedAt: createdAt,
	}

	if err := h.ClippingService.Create(clipping); err != nil {
		return mvc.Response{
			Code:   http.StatusForbidden,
			Object: NewJSONOutput(http.StatusForbidden, err, nil),
		}
	}

	return mvc.Response{
		Code:   http.StatusOK,
		Object: NewJSONOutput(http.StatusOK, nil, clipping),
	}
}

type localClippings struct {
	Clippings []localClippingItem `json:"clippings"`
}

func (h *ClippingHandler) PostMultipCreate(jwtUid model.UserID) output {
	var data localClippings

	lock := redislock.New(db.Redis)

	if err := h.Ctx.ReadJSON(&data); err != nil {
		return NewJSONOutput(http.StatusBadRequest, err, nil)
	}

	results := []model.Clipping{}

	// 并发插入会导致数据库的 seq 错乱，所以这里需要一个锁
	locker, err := lock.Obtain("lock:clippings:create", time.Minute, nil)
	if err != nil {
		return NewJSONOutput(http.StatusInternalServerError, err, nil)
	}

	defer locker.Release()

	bookTitles := make([]string, 0)

	for _, item := range data.Clippings {
		t, err := time.Parse(time.RFC3339, item.CreatedAt)
		if err != nil {
			t = time.Now()
		}
		clipping := &model.Clipping{
			Title:     item.Title,
			Content:   item.Content,
			BookID:    item.BookID,
			PageAt:    item.PageAt,
			CreatedBy: jwtUid,
			CreatedAt: t,
		}

		if err := h.ClippingService.Create(clipping); err != nil {
			return NewJSONOutput(http.StatusBadGateway, err, nil)
		}
		results = append(results, *clipping)

		has := false
		for _, title := range bookTitles {
			if title == item.Title {
				has = true
			}
		}
		if !has {
			bookTitles = append(bookTitles, item.Title)
		}
	}

	workers.Enqueue(worker.UPDATE_CLIPPINGS_BOOKS, "Add", bookTitles)

	return NewJSONOutput(http.StatusOK, nil, results)
}

func (h *ClippingHandler) GetBooksBy(id int64) output {
	take, _ := h.Ctx.URLParamInt("take")
	from, _ := h.Ctx.URLParamInt("from")
	after, _ := h.Ctx.URLParamInt("after")

	logrus.Println(take, from, after)

	clippingsDoubanID, err := h.UserService.Books(id, take, from, after)

	if err != nil {
		return NewJSONOutput(http.StatusInternalServerError, err, nil)
	}

	books := make([]model.Book, 0)

	// TODO: 并行
	for _, doubanID := range clippingsDoubanID {
		book, err := h.BookService.Search(doubanID)
		if err == nil {
			books = append(books, book)
			continue
		}
	}

	return NewJSONOutput(http.StatusOK, nil, books)
}
