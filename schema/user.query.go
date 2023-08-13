package schema

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/clipping"
	"github.com/clippingkk/clippingkk-api/ent/device"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/go-redis/cache/v9"
)

type userAnalysisTimelineRowResponse struct {
	DoubanID string
	FirstRow ent.Clipping
	LastRow  ent.Clipping
	Count    int
}

func (u userAnalysis) TimelineLastYear(ctx context.Context) (result []userAnalysisTimelineRowResponse, err error) {
	cacheKey := fmt.Sprintf("app:%d:analysis:%d", u.user.ID, time.Now().Year())
	db.Cache.Get(ctx, cacheKey, &result)
	if len(result) > 0 {
		return
	}

	bookIDs, err := model.
		EntClient.
		Clipping.
		Query().
		Where(clipping.BookIdNotIn("", "0")).
		Where(func(s *sql.Selector) {
			s.Where(
				sql.ExprP(
					fmt.Sprintf(
						"%s BETWEEN %s AND %s", clipping.FieldCreatedAt, "now() - interval '2 year'", "now()"),
				),
			)
		}).
		GroupBy(clipping.FieldBookId).
		Strings(ctx)
	if err != nil {
		return
	}

	for _, bid := range bookIDs {
		firstRow, err := model.
			EntClient.
			Clipping.
			Query().
			Order(ent.Asc(clipping.FieldCreatedAt)).
			First(ctx)
		if err != nil {
			return result, err
		}
		lastRow, err := model.
			EntClient.
			Clipping.
			Query().
			Order(ent.Desc(clipping.FieldCreatedAt)).
			First(ctx)
		if err != nil {
			return result, err
		}
		count, err := model.
			EntClient.
			Clipping.
			Query().
			Count(ctx)
		if err != nil {
			return result, err
		}
		result = append(result, userAnalysisTimelineRowResponse{
			DoubanID: bid,
			FirstRow: *firstRow,
			LastRow:  *lastRow,
			Count:    count,
		})
	}

	go db.Cache.Set(&cache.Item{
		Ctx:   ctx,
		Key:   cacheKey,
		Value: result,
		TTL:   time.Hour * 24,
	})
	return
}

func (u userAnalysisTimelineRowResponse) BookDoubanID() string {
	return u.DoubanID
}
func (u userAnalysisTimelineRowResponse) ClippingsCount() int32 {
	return int32(u.Count)
}
func (u userAnalysisTimelineRowResponse) StartAt() string {
	return u.FirstRow.CreatedAt.Format(time.RFC3339)
}
func (u userAnalysisTimelineRowResponse) LastAt() string {
	return u.LastRow.CreatedAt.Format(time.RFC3339)
}

type deviceInfoResponse struct {
	di ent.Device
}

func (u userResponse) Devices(ctx context.Context) (result []deviceInfoResponse, err error) {
	if !isRequesterMe(ctx, u.user.ID) {
		err = errors.New("permission deny")
		return
	}
	devices, err := model.EntClient.Device.
		Query().
		Where(device.UserId(u.user.ID)).
		All(ctx)

	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}

	for _, di := range devices {
		result = append(result, deviceInfoResponse{
			di: *di,
		})
	}
	return

}

func (d deviceInfoResponse) DeviceId() string {
	return d.di.DeviceId
}
func (d deviceInfoResponse) DeviceName() string {
	return d.di.DeviceName
}
func (d deviceInfoResponse) AppVersion() string {
	return d.di.AppVersion
}
func (d deviceInfoResponse) IosDeviceToken() string {
	return d.di.IosDeviceToken
}
func (d deviceInfoResponse) Os() string {
	return string(d.di.Os)
}
func (d deviceInfoResponse) OsVersion() string {
	return d.di.OsVersion
}

func (d deviceInfoResponse) CreatedAt() string {
	return d.di.CreateTime.Format(time.RFC3339)
}
