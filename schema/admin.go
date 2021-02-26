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

type adminDashboardArgs struct {
	Pagination paginationLegacy
}

type adminDashboardResponse struct {
	pagination paginationLegacy
}

type uncheckedBook struct {
	title string
}

func (_ *QueryResolver) AdminDashboard(ctx context.Context, args adminDashboardArgs) (adminDashboardResponse, error) {

	if !isAdmin(ctx) {
		return adminDashboardResponse{}, errors.New("not admin")
	}

	return adminDashboardResponse{
		pagination: args.Pagination,
	}, nil
}

func (a adminDashboardResponse) UncheckedBooks() ([]uncheckedBook, error) {
	result := make([]uncheckedBook, 0)
	books, err := clippingService.HomelessBooks(50, int(a.pagination.Offset))

	if err != nil {
		return result, err
	}

	for _, b := range books {
		result = append(result, uncheckedBook{
			title: b,
		})
	}

	return result, nil
}

func (u uncheckedBook) Title() string {
	return u.title
}

type exportDataArgs struct {
	Destination string
	Args        string
}

func getExportDataLimitKey(uid int) string {
	return fmt.Sprintf("admin:export:id:%d", uid)
}

func (QueryResolver) ExportData(ctx context.Context, args exportDataArgs) (bool, error) {
	// TODO: set to
	if args.Destination != "flomo" {
		return false, errors.New("not support yet")
	}

	userID := ctx.Value("userId").(int)
	if userID <= 0 {
		return false, errors.New("Unauthorized")
	}

	if exist := db.Cache.Exists(ctx, getExportDataLimitKey(userID)); exist == true {
		return false, errors.New("only avaliable for one download within 14 days")
	}

	db.Cache.Set(&cache.Item{
		Ctx:   ctx,
		Key:   getExportDataLimitKey(userID),
		Value: true,
		TTL:   time.Hour * 24 * 14,
	})

	payload := worker.ExportToFlomoPayload{
		UID:      userID,
		Endpoint: args.Args,
	}
	buf, _ := json.Marshal(payload)
	jid, err := worker.WorkerProducer.Enqueue(worker.EXPORT_TO_FLOMO, "Add", string(buf))
	if err != nil {
		return false, err
	}

	logrus.Println("export to flomo: ", userID, args.Destination, jid)
	return true, nil
}
