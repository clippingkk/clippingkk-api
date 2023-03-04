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

	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/getsentry/sentry-go"
	"github.com/hibiken/asynq"
	"github.com/sirupsen/logrus"
)

func exportToNotion(ctx context.Context, t *asynq.Task) error {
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

	clippings, err := dumpAllClippings(payload.UID)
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

	svc := model.NewNotionService(strings.TrimSpace(endpoints[0]))

	if err := svc.Write(strings.TrimSpace(endpoints[1]), clippings); err != nil {
		sentry.CaptureException(err)
		return err
	}

	logrus.Println("export to notion end")
	// TODO: send notification
	return nil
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

	clippings, err := dumpAllClippings(payload.UID)
	if err != nil {
		return err
	}

	if len(clippings) == 0 {
		logrus.Println("skip export")
		return nil
	}

	for _, c := range clippings {
		buf, err := json.Marshal(flomoPayload{
			Content: fmt.Sprintf("#%s \n %s \n 摘录于 %s \n https://clippingkk.annatarhe.com/dash/%d/clippings/%d", c.Title, c.Content, c.CreatedAt.Format(time.RFC3339), payload.UID, c.ID),
		})
		if err != nil {
			logrus.Errorln(err)
			return err
		}
		resp, err := http.Post(payload.Endpoint, "application/json", bytes.NewBuffer(buf))
		if err != nil {
			logrus.Errorln(err)
			return err
		}

		if resp.StatusCode >= 400 {
			return errors.New(resp.Status)
		}
	}

	return nil
}

func exportToEmail(ctx context.Context, t *asynq.Task) error {
	uid := utils.ByteArrayToInt(t.Payload())

	u := model.User{
		ID: uid,
	}

	if err := u.LoadByID(u.ID); err != nil {
		return err
	}

	// TODO: 邮件发附件实在太麻烦了。后面再做

	// clippings, err := dumpAllClippings(uid)

	// if err != nil {
	// 	return err
	// }

	return nil
}

func dumpAllClippings(uid int) ([]model.Clipping, error) {
	ctx := context.Background()
	result := make([]model.Clipping, 0)
	count, err := model.FetchClippingsCount(ctx, uid)

	if err != nil {
		return result, err
	}

	for cursor := 0; cursor < count; cursor += 1000 {
		resp, err := model.FetchClippings(ctx, uid, 1000, cursor, nil)

		if err != nil {
			return result, err
		}

		result = append(result, resp...)
	}

	return result, nil
}
