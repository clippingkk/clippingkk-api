package worker

import (
	"strings"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/db"
	"git.annatarhe.com/kindle-viewer/clippingkk-api/model"
	"github.com/getsentry/raven-go"
	"github.com/jrallison/go-workers"
)

func updateBookInfo(msg *workers.Msg) {

	doubanID := msg.Args().MustString()

	var book model.Book

	if err := db.DB.Get(&book, "SELECT * FROM books WHERE douban_id=$1 AND image NOT LIKE $2", doubanID, "clippingkk%"); err != nil {
		raven.CaptureErrorAndWait(err, nil)
		return
	}

	imageService := model.NewImageService()

	bookImageSlice := strings.Split(book.Image, "/")

	filename, err := imageService.Upload(book.Image, bookImageSlice[len(bookImageSlice)-1])
	if err != nil {
		raven.CaptureErrorAndWait(err, nil)
		return
	}

	if _, err := db.DB.Exec("UPDATE books SET image = $1 WHERE douban_id = $2", filename, doubanID); err != nil {
		raven.CaptureErrorAndWait(err, nil)
		return
	}
}
