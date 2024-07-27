package worker

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/getsentry/sentry-go"
	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"go.opentelemetry.io/otel"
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

	UPDATE_CLIPPINGS_ON_NOUN_DELETED = "UPDATE_CLIPPINGS_ON_NOUN_DELETED"
)

var WorkerProducer *asynq.Client
var mailService model.MailService
var imageService model.ImageService
var appleService model.AppleService
var wenquService model.WenquService
var tracer = otel.Tracer("worker")

func InitWorker(as model.AppleService) {
	mailService = model.NewMailService()
	imageService = model.NewImageService()
	wenquService = model.NewWenquService(config.GetRuntimeConfig().WenquToken)
	appleService = as

	redisUrl := config.GetRuntimeConfig().RedisUrl
	var opt asynq.RedisClientOpt
	if redisUrl == "" {
		opt = asynq.RedisClientOpt{
			Addr:     config.RedisHost,
			Password: config.RedisPass,
			DB:       config.RedisDB,
		}
	} else {
		redisOpts, err := redis.ParseURL(redisUrl)
		if err != nil {
			logrus.Panicln(err)
		}
		opt = asynq.RedisClientOpt{
			Addr:     redisOpts.Addr,
			Password: redisOpts.Password,
			DB:       redisOpts.DB,
		}
	}
	opt.DB = 2

	WorkerProducer = asynq.NewClient(opt)

	srv := asynq.NewServer(
		opt,
		asynq.Config{
			Concurrency: 1,
			// Optionally specify multiple queues with different priority.
			Queues: map[string]int{
				"critical": 6,
				"default":  3,
				"low":      1,
			},
		},
	)

	mux := asynq.NewServeMux()
	mux.Use(func(next asynq.Handler) asynq.Handler {
		return asynq.HandlerFunc(func(ctx context.Context, task *asynq.Task) error {
			ctx, trace := tracer.Start(ctx, fmt.Sprintf("worker:%s", task.Type()))
			defer trace.End()
			err := next.ProcessTask(ctx, task)
			if err != nil {
				trace.RecordError(err)
				sentry.CaptureException(err)
			}
			return err
		})
	})
	mux.HandleFunc(CANCEL_WECHAT_BIND, cancelWechatBind)
	mux.HandleFunc(CANCEL_APPLE_BIND, cancelAppleBind)
	mux.HandleFunc(DESTROY_USER_IF_NOT_VALID, destroyUserIfNotValid)
	mux.HandleFunc(DESTORY_USER_ACCOUNT, destroyUserAccount)
	mux.HandleFunc(EXPORT_TO_EMAIL, exportToEmail)
	mux.HandleFunc(EXPORT_TO_FLOMO, exportToFlomo)
	mux.HandleFunc(EXPORT_TO_NOTION, exportToNotion)
	mux.HandleFunc(UPDATE_CLIPPINGS_ON_NOUN_DELETED, updateClippingsOnNounDeleted)

	logrus.Println("worker running")
	if err := srv.Run(mux); err != nil {
		logrus.Panicln("could not run server: ", err)
	}

}

func NewTaskCancelWechatBind(email string) *asynq.Task {
	return asynq.NewTask(CANCEL_WECHAT_BIND, []byte(email))
}
func NewTaskCancelAppleBind(email string) *asynq.Task {
	return asynq.NewTask(CANCEL_APPLE_BIND, []byte(email))
}
func NewTaskDestroyUserIfNotValid(uid int) *asynq.Task {
	return asynq.NewTask(DESTROY_USER_IF_NOT_VALID, utils.IntToByteArray(uid))
}
func NewTaskDestroyUserAccount(uid int) *asynq.Task {
	return asynq.NewTask(DESTORY_USER_ACCOUNT, utils.IntToByteArray(uid))
}
func NewTaskExportToEmail(payload ExportToMailPayload) *asynq.Task {
	args, _ := json.Marshal(payload)
	return asynq.NewTask(EXPORT_TO_EMAIL, args)
}
func NewTaskExportToFlomo(payload []byte) *asynq.Task {
	return asynq.NewTask(EXPORT_TO_FLOMO, payload)
}
func NewTaskExportToNotion(payload []byte) *asynq.Task {
	return asynq.NewTask(EXPORT_TO_NOTION, payload)
}

func NewTaskUpdateClippingsOnNounDeleted(payload UpdateClippingsOnNounDeletedPayload) (*asynq.Task, error) {
	pl, err := json.Marshal(payload)

	if err != nil {
		return nil, err
	}

	return asynq.NewTask(UPDATE_CLIPPINGS_ON_NOUN_DELETED, pl), nil
}
