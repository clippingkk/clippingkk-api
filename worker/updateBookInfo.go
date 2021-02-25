package worker

import (
	"database/sql"
	"errors"
	"strings"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/model"
	workers "github.com/digitalocean/go-workers2"
	"github.com/getsentry/raven-go"
	"github.com/sirupsen/logrus"
)

type dbDataCount struct {
	Count int `db:"count"`
}

func isBookFetched(doubanID string) (bool, error) {
	var count dbDataCount

	err := db.DB.Get(&count, "SELECT count(*) as count FROM books where douban_id = $1 and image like $2", doubanID, "clippingkk%")

	if err != nil && errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return count.Count > 0, nil
}

func updateBookInfo(msg *workers.Msg) error {
	doubanID := msg.Args().MustString()

	var book model.Book

	if err := db.DB.Get(&book, "SELECT * FROM books WHERE douban_id=$1 AND image NOT LIKE $2 limit 1", doubanID, "clippingkk%"); err != nil {
		raven.CaptureErrorAndWait(err, nil)
		return err
	}

	var count dbDataCount

	if err := db.DB.Get(&count, "SELECT count(*) as count FROM books where douban_id = $1", doubanID); err != nil {
		logrus.Errorln(err)
		raven.CaptureErrorAndWait(err, nil)
		return err
	}

	if count.Count > 1 {
		// delete
		fetched, err := isBookFetched(doubanID)

		if err != nil {
			logrus.Errorln(err)
			raven.CaptureErrorAndWait(err, nil)
			return err
		}

		deleteCount := count.Count

		if !fetched {
			deleteCount--
		}

		if _, err := db.DB.Exec("delete from books where id IN (select id from books where douban_id = $1 and image not like $2 limit $3)", doubanID, "clippingkk%", deleteCount); err != nil {
			logrus.Errorln(err)
			raven.CaptureErrorAndWait(err, nil)
			return err
		}

		logrus.Infoln("delete duplicated count: ", deleteCount)
	}

	imageService := model.NewImageService()

	bookImageSlice := strings.Split(book.Image, "/")

	filename, err := imageService.Upload(book.Image, bookImageSlice[len(bookImageSlice)-1])
	if err != nil {
		raven.CaptureErrorAndWait(err, nil)
		return err
	}

	if _, err := db.DB.Exec("UPDATE books SET image = $1 WHERE douban_id = $2", filename, doubanID); err != nil {
		raven.CaptureErrorAndWait(err, nil)
		return err
	}
	return nil
}
