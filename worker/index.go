package worker

import (
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/model"
	workers "github.com/digitalocean/go-workers2"
	"github.com/sirupsen/logrus"
)

const (
	UPDATE_CLIPPINGS_BOOKS    = "UPDATE_CLIPPINGS_BOOKS"
	UPDATE_BOOK_INFO          = "UPDATE_BOOK_INFO"
	CANCEL_WECHAT_BIND        = "CANCEL_WECHAT_BIND"        // 取消微信绑定，目前仅支持提审的特殊微信账户
	CANCEL_APPLE_BIND         = "CANCEL_APPLE_BIND"         // 取消 Sign in with Apple 绑定，目前仅支持提审的特殊 Apple 账户
	DESTROY_USER_IF_NOT_VALID = "DESTROY_USER_IF_NOT_VALID" // 注册之后如果没有同意则 24h 后删除账户
	DESTORY_USER_ACCOUNT      = "DESTORY_USER_ACCOUNT"

	EXPORT_TO_NOTION = "EXPORT_TO_NOTION"
	EXPORT_TO_FLOMO  = "EXPORT_TO_FLOMO"
	EXPORT_TO_EMAIL  = "EXPORT_TO_EMAIL"
)

var WorkerManager *workers.Manager
var WorkerProducer *workers.Producer
var mailService model.MailService

func InitWorker() {
	mailService = model.NewMailService()

	m, err := workers.NewManagerWithRedisClient(workers.Options{
		Database:  2,
		PoolSize:  10,
		ProcessID: "1",
	}, db.Redis)

	if err != nil {
		logrus.Panicln(err)
		return
	}

	// m.AddWorker(UPDATE_CLIPPINGS_BOOKS, 1, updateClippingsBookProcessor)
	// m.AddWorker(UPDATE_BOOK_INFO, 1, updateBookInfo)
	m.AddWorker(CANCEL_WECHAT_BIND, 1, cancelWechatBind)
	m.AddWorker(CANCEL_APPLE_BIND, 1, cancelAppleBind)
	m.AddWorker(DESTROY_USER_IF_NOT_VALID, 1, destroyUserIfNotValid)
	m.AddWorker(DESTORY_USER_ACCOUNT, 1, destroyUserAccount)
	m.AddWorker(EXPORT_TO_EMAIL, 1, exportToEmail, notSupportYet)
	m.AddWorker(EXPORT_TO_FLOMO, 1, exportToFlomo)
	m.AddWorker(EXPORT_TO_NOTION, 1, exportToNotion)

	WorkerManager = m

	// if flag.Lookup("test.v") != nil {
	// 	return
	// }

	WorkerProducer = m.Producer()

	logrus.Println("worker running")
	WorkerManager.Run()
}
