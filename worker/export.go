package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/getsentry/sentry-go"
	"github.com/hibiken/asynq"
	"github.com/resendlabs/resend-go"
	"github.com/sirupsen/logrus"
	"go.opentelemetry.io/otel/attribute"
)

func exportToNotion(ctx context.Context, t *asynq.Task) error {
	_, span := tracer.Start(ctx, "notion")
	defer span.End()
	payloadStr := string(t.Payload())

	var payload ExportToFlomoPayload

	if err := json.Unmarshal([]byte(payloadStr), &payload); err != nil {
		return err
	}

	u := model.User{
		ID: payload.UID,
	}
	if err := u.LoadByID(u.ID); err != nil {
		return err
	}

	clippings, err := dumpAllClippings(ctx, payload.UID)
	if err != nil {
		return err
	}

	if len(clippings) == 0 {
		logrus.Println("skip export")
		return nil
	}

	// format: token | page id
	endpoints := strings.Split(payload.Endpoint, "|")
	if len(endpoints) != 2 {
		return errors.New("endpoint invalid" + payload.Endpoint)
	}

	notionToken := strings.TrimSpace(endpoints[0])
	pageId := strings.TrimSpace(endpoints[1])
	svc := model.NewNotionService(strings.TrimSpace(notionToken))

	bookIds := make([]string, 0)
	for _, c := range clippings {
		found := false
		if len(bookIds) > 0 {
			for _, id := range bookIds {
				if id == c.BookID {
					found = true
					break
				}
			}
		}
		if found {
			continue
		}
		bookIds = append(bookIds, c.BookID)
	}

	books, err := wenquService.GetBooks(ctx, bookIds)
	if err != nil {
		return err
	}

	err = svc.Export(ctx, pageId, books, clippings)
	if err != nil {
		logrus.Errorln(err)
		sentry.CaptureException(err)
		span.RecordError(err)
		return err
	}

	_, pushSpan := tracer.Start(ctx, "push.apple")
	if err := appleService.PushExportFinished(ctx, u.ID, false); err != nil {
		logrus.Warnln(err)
		pushSpan.RecordError(err)
		// 有可能是设备取消授权了，没多大事儿，不报错
		err = nil
	}
	pushSpan.End()

	return mailService.SendExportNotification(ctx, u.Email)
}

type ExportToFlomoPayload struct {
	UID      int    `json:"uid"`
	Endpoint string `json:"endpoint"`
}
type flomoPayload struct {
	Content string `json:"content"`
}

func exportToFlomo(ctx context.Context, t *asynq.Task) error {
	payloadStr := string(t.Payload())

	var payload ExportToFlomoPayload

	if err := json.Unmarshal([]byte(payloadStr), &payload); err != nil {
		return err
	}

	u := model.User{
		ID: payload.UID,
	}
	if err := u.LoadByID(u.ID); err != nil {
		return err
	}

	clippings, err := dumpAllClippings(ctx, payload.UID)
	if err != nil {
		return err
	}

	if len(clippings) == 0 {
		logrus.Println("skip export")
		return nil
	}

	_, span := tracer.Start(ctx, "flomo")
	for _, c := range clippings {
		buf, err := json.Marshal(flomoPayload{
			Content: fmt.Sprintf("#%s \n %s \n 摘录于 %s \n https://clippingkk.annatarhe.com/dash/%d/clippings/%d", c.Title, c.Content, c.CreatedAt.Format(time.RFC3339), payload.UID, c.ID),
		})
		if err != nil {
			logrus.Errorln(err)
			span.RecordError(err)
			span.End()
			return err
		}
		resp, err := http.Post(payload.Endpoint, "application/json", bytes.NewBuffer(buf))
		if err != nil {
			logrus.Errorln(err)
			span.RecordError(err)
			span.End()
			return err
		}

		if resp.StatusCode >= 400 {
			span.End()
			return errors.New(resp.Status)
		}
	}
	span.End()

	_, pushSpan := tracer.Start(ctx, "pushApple")
	if err := appleService.PushExportFinished(ctx, u.ID, false); err != nil {
		pushSpan.RecordError(err)
		pushSpan.End()
		return err
	}
	pushSpan.End()
	return mailService.SendExportNotification(ctx, u.Email)
}

type ExportToMailPayload struct {
	UID   int    `json:"uid"`
	Email string `json:"email"`
}

func exportToEmail(ctx context.Context, t *asynq.Task) error {
	payloadStr := string(t.Payload())

	var payload ExportToMailPayload

	if err := json.Unmarshal([]byte(payloadStr), &payload); err != nil {
		return err
	}

	u, err := model.EntClient.User.Get(ctx, payload.UID)

	if err != nil {
		return err
	}

	clippings, err := dumpAllClippings(ctx, u.ID)

	if err != nil {
		return err
	}

	clippingsBuf, err := json.Marshal(clippings)

	if err != nil {
		return err
	}

	f := bytes.NewReader(clippingsBuf)

	s3FileName := fmt.Sprintf("exports/%d-%d.json", payload.UID, time.Now().Unix())

	_, span := tracer.Start(ctx, "s3")
	span.SetAttributes(attribute.String("s3Path", s3FileName))

	contentType := "application/json; charset=utf-8"

	destFile, err := imageService.UploadImage(ctx, f, s3FileName, f.Size(), model.UploadOptions{
		ContentType: &contentType,
	})
	if err != nil {
		span.RecordError(err)
		span.End()
		return err
	}
	span.End()

	s3FileUrl := fmt.Sprintf("%s/%s", config.GetRuntimeConfig().S3Host, destFile)

	_, pushSpan := tracer.Start(ctx, "push.apple")
	if err := appleService.PushExportFinished(ctx, u.ID, true); err != nil {
		pushSpan.RecordError(err)
		logrus.Errorln(err)
		sentry.CaptureException(err)
		err = nil
	}
	pushSpan.End()

	return mailService.SendExportMailResult(ctx, payload.Email, s3FileUrl, []resend.Attachment{
		{
			Filename: fmt.Sprintf("%s-clippings.json", u.Name),
			Content:  string(clippingsBuf),
			Path:     s3FileUrl,
		},
	})
}

func dumpAllClippings(ctx context.Context, uid int) ([]model.Clipping, error) {
	_, span := tracer.Start(ctx, "dumpData")
	defer span.End()
	result := make([]model.Clipping, 0)
	count, err := model.FetchClippingsCount(ctx, uid)

	if err != nil {
		span.RecordError(err)
		return result, err
	}

	span.SetAttributes(attribute.Int("count", count))

	for cursor := 0; cursor < count; cursor += 1000 {
		resp, err := model.FetchClippings(ctx, uid, 1000, cursor, nil)

		if err != nil {
			span.RecordError(err)
			return result, err
		}

		result = append(result, resp...)
	}

	return result, nil
}
