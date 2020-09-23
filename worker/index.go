package worker

import (
	"flag"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/jrallison/go-workers"
)

const (
	UPDATE_CLIPPINGS_BOOKS    = "UPDATE_CLIPPINGS_BOOKS"
	UPDATE_BOOK_INFO          = "UPDATE_BOOK_INFO"
	CANCEL_WECHAT_BIND        = "CANCEL_WECHAT_BIND"        // 取消微信绑定，目前仅支持提审的特殊微信账户
	DESTROY_USER_IF_NOT_VALID = "DESTROY_USER_IF_NOT_VALID" // 注册之后如果没有同意则 24h 后删除账户
)

func InitWorker() {
	db.InitDB()
	db.InitRedis()
	workers.Configure(map[string]string{
		// location of redis instance
		"server":   config.RedisHost,
		"password": config.RedisPass,
		// instance of the database
		"database": "2",
		// number of connections to keep open with redis
		"pool": "30",
		// unique process id for this instance of workers (for proper recovery of inprogress jobs on crash)
		"process": "1",
	})
	if flag.Lookup("test.v") != nil {
		return
	}

	workers.Process(UPDATE_CLIPPINGS_BOOKS, updateClippingsBookProcessor, 1)
	workers.Process(UPDATE_BOOK_INFO, updateBookInfo, 1)
	workers.Process(CANCEL_WECHAT_BIND, cancelWechatBind, 1)
	workers.Process(DESTROY_USER_IF_NOT_VALID, destroyUserIfNotValid, 1)

	workers.Run()
}
