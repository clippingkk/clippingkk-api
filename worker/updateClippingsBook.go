package worker

import (
	"database/sql"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/getsentry/raven-go"
	"github.com/jrallison/go-workers"
	log "github.com/sirupsen/logrus"
)

func updateClippingsBookProcessor(msg *workers.Msg) {
	titles := msg.Args().MustStringArray()
	bookService := model.NewBookService()

	for _, title := range titles {
		var bookID string
		log.Println("do title", title)
		err := db.DB.Get(&bookID, "SELECT book_id FROM clippings WHERE title = $1", title)
		log.Println("do title done", err, bookID)
		if err != nil && err != sql.ErrNoRows {
			raven.CaptureErrorAndWait(err, nil)
			continue
		}

		// 数据库没找到，从 douban api 里找
		if err != nil || bookID == "0" {
			log.Println("fetch book from db", err)
			if err != nil && err != sql.ErrNoRows {
				raven.CaptureErrorAndWait(err, nil)
				continue
			}

			// 从 douban api 拉数据
			book, raw, err := bookService.Fetch(title)
			log.Println("fetch book done", err)

			if err != nil {
				raven.CaptureErrorAndWait(err, nil)
				continue
			}

			bookID = book.ID

			// 保存图书信息
			if _, err := bookService.Save(book, raw); err != nil {
				raven.CaptureErrorAndWait(err, nil)
				continue
			}

			log.Println("book id will update", bookID)
			if _, err := workers.Enqueue(UPDATE_BOOK_INFO, "Add", bookID); err != nil {
				raven.CaptureErrorAndWait(err, nil)
				continue
			}
		}

		// 保存到这个 clipping id 的 book_id 里
		if _, err := db.DB.Exec("UPDATE clippings SET book_id = $1 WHERE title = $2", bookID, title); err != nil {
			raven.CaptureErrorAndWait(err, nil)
			continue
		}
	}
}
