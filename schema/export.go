package schema

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/go-redis/cache/v9"
	"github.com/hibiken/asynq"
	"github.com/sirupsen/logrus"
)

type ExportDestination string

const (
	ExportDestinationFlomo  ExportDestination = "flomo"
	ExportDestinationNotion ExportDestination = "notion"
	ExportDestinationMail   ExportDestination = "mail"
)

type exportDataArgs struct {
	Destination ExportDestination
	Args        string
}

func getExportDataLimitKey(uid int) string {
	return fmt.Sprintf("admin:export:id:%d", uid)
}

func (QueryResolver) ExportData(ctx context.Context, args exportDataArgs) (bool, error) {
	userID := ctx.Value("userId").(int)
	if userID <= 0 {
		return false, NewGraphQLHttpError(http.StatusUnauthorized, errors.New("Unauthorized"))
	}

	if err := isPremium(ctx); err != nil {
		return false, NewGraphQLHttpError(http.StatusPaymentRequired, err)
	}

	if exist := db.Cache.Exists(ctx, getExportDataLimitKey(userID)); exist {
		if !config.GetRuntimeConfig().IsDev {
			return false, NewGraphQLHttpError(http.StatusTooManyRequests, errors.New("only avaliable for one download every 3 minutes"))
		}
	}

	db.Cache.Set(&cache.Item{
		Ctx:   ctx,
		Key:   getExportDataLimitKey(userID),
		Value: true,
		TTL:   time.Minute * 3,
	})

	payload := worker.ExportToFlomoPayload{
		UID:      userID,
		Endpoint: args.Args,
	}
	buf, _ := json.Marshal(payload)

	var taskReq *asynq.Task

	if args.Destination == ExportDestinationFlomo {
		taskReq = worker.NewTaskExportToFlomo(buf)
	}
	if args.Destination == ExportDestinationNotion {
		taskReq = worker.NewTaskExportToNotion(buf)
	}
	if args.Destination == ExportDestinationMail {
		taskReq = worker.NewTaskExportToEmail(worker.ExportToMailPayload{
			UID:   userID,
			Email: args.Args,
		})
	}
	if taskReq == nil {
		return false, NewGraphQLHttpError(http.StatusNotImplemented, errors.New("not support yet"))
	}

	jb, err := worker.WorkerProducer.EnqueueContext(ctx, taskReq)

	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return false, err
	}

	logrus.Infoln("export to ", args.Destination, userID, args.Destination, jb.ID)
	return true, nil
}
