package schema

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/webhook"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/getsentry/sentry-go"
	"github.com/sirupsen/logrus"
	oteltrace "go.opentelemetry.io/otel/trace"
)

func onCreateClippingsHook(ctx context.Context, userID int, clippings []model.Clipping) {
	tracer, _ := ctx.Value(model.OtelTracerKey).(oteltrace.Tracer)
	_, span := tracer.Start(ctx, "webhook.execute")
	defer span.End()
	if len(clippings) == 0 || userID == 0 {
		return
	}

	// step 1: find your predefined webhook url
	ui, err := model.EntClient.User.Get(ctx, userID)

	if err != nil {
		sentry.CaptureException(err)
		logrus.Errorln(err)
		span.RecordError(err)
		return
	}

	if !isUserPremium(ui) {
		return
	}

	hook, err := model.EntClient.WebHook.Query().
		Where(webhook.Owner(userID)).
		Where(webhook.Step(0)).
		Only(ctx)

	if err != nil {
		if !ent.IsNotFound(err) {
			sentry.CaptureException(err)
			logrus.Errorln(err)
		}
		return
	}

	buf, err := json.Marshal(clippings)

	if err != nil {
		sentry.CaptureException(err)
		logrus.Errorln(err)
		span.RecordError(err)
		return
	}

	// step 2: create a new http client to send post data with payload
	query := make(url.Values)
	query.Set("ownerId", strconv.Itoa(userID))
	requestURL, err := url.Parse(hook.HookUrl)
	if err != nil {
		sentry.CaptureException(err)
		logrus.Errorln(err)
		span.RecordError(err)
		return
	}

	requestURL.RawQuery = query.Encode()

	req, err := http.NewRequest(http.MethodPost, requestURL.String(), bytes.NewBuffer(buf))
	if err != nil {
		sentry.CaptureException(err)
		logrus.Errorln(err)
		span.RecordError(err)
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CKVersion", gitCommit)
	req.Header.Set("User-Agent", "clippingkk-api/v1")

	hc := &http.Client{
		Timeout: time.Minute,
	}

	res, err := hc.Do(req)

	if err != nil {
		sentry.CaptureException(err)
		logrus.Errorln(err)
		span.RecordError(err)
		return
	}

	if res.StatusCode >= 400 {
		sentry.CaptureException(errors.New(res.Status))
		logrus.Errorln(res.Status)
	}
	logrus.Infoln("webhook trigged")
}
