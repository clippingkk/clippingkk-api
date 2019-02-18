package handler

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/worker"
	"github.com/jrallison/go-workers"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/db"
	"git.annatarhe.com/kindle-viewer/clippingkk-api/model"
	lock "github.com/bsm/redis-lock"
	"github.com/kataras/iris"
)

type ClippingHandler struct {
	Ctx             iris.Context
	ClippingService model.ClippingService
	UserService     model.UserService
	BookService     model.BookService
}

// GetByUser will return clippings that created by the user
func (h *ClippingHandler) GetClippingsBy(uid model.UserID) output {
	take, _ := h.Ctx.URLParamInt("take")
	from, _ := h.Ctx.URLParamInt("from")

	clippings, err := h.UserService.Clippings(uid, take, from)

	if err != nil {
		log.Println(err)
		return NewJSONOutput(http.StatusInternalServerError, err, nil)
	}

	return NewJSONOutput(http.StatusOK, nil, clippings)
}

// TODO: GetBookBy change url to douban book like
// curl "https://api.clippingkk.annatarhe.com/api/clippings/book/Bad^%^20Blood:^%^20Secrets^%^20and^%^20Lies^%^20in^%^20a^%^20Silicon^%^20Valley^%^20Startup" -H "pragma: no-cache" -H "cookie: _ga=GA1.2.544394531.1540256127; _gid=GA1.2.1110131905.1550315980" -H "origin: https://kindle.annatarhe.com" -H "accept-encoding: gzip, deflate, br" -H "accept-language: zh,en;q=0.9,zh-CN;q=0.8,zh-TW;q=0.7" -H "authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpZCI6MX0.5PpqJsOWOV7JWkFAheOHswZ4P7QcPMyTUlqKeyUHWGY" -H "accept: */*" -H "user-agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/72.0.3626.109 Safari/537.36" -H "cache-control: no-cache" -H "authority: api.clippingkk.annatarhe.com" -H "referer: https://kindle.annatarhe.com/dash/1/clippings/284" --compressed
func (h *ClippingHandler) GetBookBy(title string) output {
	book, err := h.BookService.Search(title)
	if err == nil {
		return NewJSONOutput(http.StatusOK, nil, book)
	}

	if err != nil && err != sql.ErrNoRows {
		return NewJSONOutput(http.StatusInternalServerError, err, nil)
	}

	dbBook, raw, err := h.BookService.Fetch(title)

	if err != nil {
		return NewJSONOutput(http.StatusInternalServerError, err, nil)
	}

	newBook, err := h.BookService.Save(dbBook, raw)

	if err != nil {
		return NewJSONOutput(http.StatusInternalServerError, err, nil)
	}

	return NewJSONOutput(http.StatusOK, nil, newBook)
}

func (h *ClippingHandler) GetBy(id model.ClippingID) output {
	cid, err := h.Ctx.Params().GetInt64("param1")
	if err != nil {
		return NewJSONOutput(http.StatusBadRequest, err, nil)
	}

	clipping := &model.Clipping{
		ID: cid,
	}
	if err := h.ClippingService.Load(clipping); err != nil {
		if err == sql.ErrNoRows {
			return NewJSONOutput(http.StatusNotFound, err, nil)
		}
		return NewJSONOutput(http.StatusInternalServerError, err, nil)
	}
	return NewJSONOutput(http.StatusOK, nil, clipping)
}

type localClippingItem struct {
	Title     string `json:"title"`
	Content   string `json:"content"`
	BookID    string `json:"bookId"`
	PageAt    string `json:"pageAt"`
	CreatedAt string `json:"createdAt"`
}

func (h *ClippingHandler) PostCreate(jwtUid model.UserID) output {
	var clippingItem localClippingItem

	if err := h.Ctx.ReadJSON(&clippingItem); err != nil {
		return NewJSONOutput(http.StatusBadRequest, err, nil)
	}

	createdAt, err := time.Parse("2019-02-01T15:37:26.824Z", clippingItem.CreatedAt)
	if err != nil {
		log.Println("parse time error", err)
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
		return NewJSONOutput(http.StatusForbidden, err, nil)
	}

	return NewJSONOutput(http.StatusOK, nil, clipping)
}

type localClippings struct {
	Clippings []localClippingItem `json:"clippings"`
}

func (h *ClippingHandler) PostMultipCreate(jwtUid model.UserID) output {
	var data localClippings

	if err := h.Ctx.ReadJSON(&data); err != nil {
		return NewJSONOutput(http.StatusBadRequest, err, nil)
	}

	results := []model.Clipping{}

	// 并发插入会导致数据库的 seq 错乱，所以这里需要一个锁
	locker, err := lock.Obtain(db.Redis, "lock:clippings:create", nil)
	if err != nil {
		return NewJSONOutput(http.StatusInternalServerError, err, nil)
	}

	defer locker.Unlock()

	bookTitles := make([]string, 0)

	for _, item := range data.Clippings {
		clipping := &model.Clipping{
			Title:     item.Title,
			Content:   item.Content,
			BookID:    item.BookID,
			PageAt:    item.PageAt,
			CreatedBy: jwtUid,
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

	clippingTitles, err := h.UserService.Books(id, take, from)

	if err != nil {
		return NewJSONOutput(http.StatusInternalServerError, err, nil)
	}

	books := make([]model.Book, 0)

	// TODO: 并行
	for _, bookTitle := range clippingTitles {
		book, err := h.BookService.Search(bookTitle)
		if err == nil {
			books = append(books, book)
			continue
		}

		if err != nil && err != sql.ErrNoRows {
			return NewJSONOutput(http.StatusInternalServerError, err, nil)
		}

		dbBook, raw, err := h.BookService.Fetch(bookTitle)

		if err != nil {
			return NewJSONOutput(http.StatusInternalServerError, err, nil)
		}

		newBook, err := h.BookService.Save(dbBook, raw)

		if err != nil {
			return NewJSONOutput(http.StatusInternalServerError, err, nil)
		}

		books = append(books, *newBook)
	}

	return NewJSONOutput(http.StatusOK, nil, books)
}
