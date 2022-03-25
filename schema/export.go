package schema

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/go-redis/cache/v8"
	"github.com/sirupsen/logrus"
)

type ExportDestination string

const (
	ExportDestinationFlomo  ExportDestination = "flomo"
	ExportDestinationNotion ExportDestination = "notion"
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
		return false, errors.New("Unauthorized")
	}

	if exist := db.Cache.Exists(ctx, getExportDataLimitKey(userID)); exist {
		return false, errors.New("only avaliable for one download within 3 minutes")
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

	workerType := ""

	if args.Destination == ExportDestinationFlomo {
		workerType = worker.EXPORT_TO_FLOMO
	}
	if args.Destination == ExportDestinationNotion {
		workerType = worker.EXPORT_TO_NOTION
	}
	if workerType == "" {
		return false, errors.New("not support yet")
	}

	jid, err := worker.WorkerProducer.Enqueue(workerType, "Add", string(buf))
	if err != nil {
		return false, err
	}

	logrus.Println("export to ", args.Destination, userID, args.Destination, jid)
	return true, nil

}
