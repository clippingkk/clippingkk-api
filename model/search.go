package model

import "github.com/clippingkk/clippingkk-api/db"

type SearchService interface {
	SimpleMineSearch(uid int64, keyword string, take, offset int) (books []Book, clippings []Clipping, err error)
}

type searchService struct {
}

func NewSearchService() SearchService {
	return &searchService{}
}

func (s *searchService) SimpleMineSearch(uid int64, keyword string, take, offset int) (books []Book, clippings []Clipping, err error) {
	if err = db.DB.Select(
		&clippings,
		"SELECT * FROM clippings WHERE created_by = $1 AND (content LIKE $2 OR title LIKE $2) LIMIT $3 OFFSET $4",
		uid, "%"+keyword+"%", take, offset,
	); err != nil {
		return
	}

	if len(clippings) == 0 {
		return
	}

	// TODO: 加入书目返回
	return

	var bookIDs []string

	for _, val := range clippings {
		bookIDs = append(bookIDs, val.BookID)
	}

	// FIXME: sql 不支持 array of string, 这里必定会 500
	// sql: converting argument $1 type: unsupported type []string, a slice of string
	if err = db.DB.Select(
		&books,
		"SELECT * FROM books WHERE douban_id in ($0)",
		bookIDs,
	); err != nil {
		return
	}

	return
}
