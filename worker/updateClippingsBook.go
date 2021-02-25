package worker

import (
	"database/sql"
	"time"

	"github.com/clippingkk/clippingkk-api/model"
	"github.com/sirupsen/logrus"

	"github.com/clippingkk/clippingkk-api/db"
	workers "github.com/digitalocean/go-workers2"
	"github.com/getsentry/raven-go"
)

func updateClippingsBookProcessor(msg *workers.Msg) error {
	titles := msg.Args().MustStringArray()
	bookService := model.NewBookService()

	for _, title := range titles {
		var bookID string
		logrus.Println("do title", title)
		err := db.DB.Get(&bookID, "SELECT book_id FROM clippings WHERE title = $1", title)
		logrus.Println("do title done", err, bookID)
		if err != nil && err != sql.ErrNoRows {
			raven.CaptureErrorAndWait(err, nil)
			continue
		}

		// 数据库没找到，从 douban api 里找
		if err != nil || bookID == "0" {
			logrus.Println("fetch book from db", err)
			if err != nil && err != sql.ErrNoRows {
				raven.CaptureErrorAndWait(err, nil)
				continue
			}

			// 从 douban api 拉数据
			book, raw, err := bookService.Fetch(title)
			logrus.Println("fetch book done", err)

			if err != nil {
				logrus.Println(raw)
				raven.CaptureErrorAndWait(err, nil)
				continue
			}

			bookID = book.ID

			// 避免触发 rate limit
			time.Sleep(time.Second)

			// 保存图书信息
			if _, err := bookService.Save(book, raw); err != nil {
				raven.CaptureErrorAndWait(err, nil)
				continue
			}

			logrus.Println("book id will update", bookID)
			if _, err := WorkerProducer.Enqueue(UPDATE_BOOK_INFO, "Add", bookID); err != nil {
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

	return nil
}
