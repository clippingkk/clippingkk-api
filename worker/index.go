package worker

import (
	"git.annatarhe.com/kindle-viewer/clippingkk-api/config"
	"github.com/jrallison/go-workers"
)

const (
	UPDATE_CLIPPINGS_BOOKS = "UPDATE_CLIPPINGS_BOOKS"
	UPDATE_BOOK_INFO       = "UPDATE_BOOK_INFO"
)

func InitWorker() {
	workers.Configure(map[string]string{
		// location of redis instance
		"server": config.RedisHost,
		// instance of the database
		"database": "2",
		// number of connections to keep open with redis
		"pool": "30",
		// unique process id for this instance of workers (for proper recovery of inprogress jobs on crash)
		"process": "1",
	})

	workers.Process(UPDATE_CLIPPINGS_BOOKS, updateClippingsBookProcessor, 1)
	workers.Process(UPDATE_BOOK_INFO, updateBookInfo, 1)

	workers.Run()
}
