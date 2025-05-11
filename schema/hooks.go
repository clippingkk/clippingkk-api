package schema

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/webhook"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/getsentry/sentry-go"
	"github.com/sirupsen/logrus"
	"moul.io/http2curl"
)

func onCreateClippingsHook(ctx context.Context, userID int, clippings []model.Clipping) {
	_, span := schemaTracer.Start(ctx, "webhook.execute")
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

	err = nil

	recordCreator := model.EntClient.WebHookRecord.Create()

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

	recordCreator.SetRequestBody(string(buf))
	recordCreator.SetRequestUrl(requestURL.String())
	recordCreator.SetRequestMethod(http.MethodPost)
	recordCreator.SetWebhookID(hook.ID)

	req, err := http.NewRequest(http.MethodPost, requestURL.String(), bytes.NewBuffer(buf))
	if err != nil {
		sentry.CaptureException(err)
		logrus.Errorln(err)
		span.RecordError(err)
		return
	}

	headers := map[string]string{
		"Content-Type": "application/json",
		"X-CKVersion":  gitCommit,
		"User-Agent":   "clippingkk-api/v1",
	}

	for k, v := range headers {
		req.Header.Set(k, v)
	}
	recordCreator.SetRequestHeaders(headers)
	savedRecorder, err := recordCreator.Save(ctx)
	if err != nil {
		sentry.CaptureException(err)
		logrus.Errorln(err)
		span.RecordError(err)
		err = nil
	}

	hc := &http.Client{
		Timeout: time.Minute,
	}

	startTime := time.Now()

	res, err := hc.Do(req)

	if err != nil {
		sentry.CaptureException(err)
		logrus.Errorln(err)
		span.RecordError(err)
		if savedRecorder != nil {
			_, ex := model.EntClient.WebHookRecord.UpdateOneID(savedRecorder.ID).
				SetStartTime(startTime).
				SetResponseStatus(res.StatusCode).
				SetEndTime(time.Now()).
				SetErrorMessage(err.Error()).
				Save(ctx)
			if ex != nil {
				sentry.CaptureException(ex)
				logrus.Errorln(ex)
				span.RecordError(ex)
			}
		}
		return
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		sentry.CaptureException(err)
		logrus.Errorln(err)
		span.RecordError(err)
		return
	}
	defer res.Body.Close()

	logrus.Infoln("saved rrrrrr", savedRecorder)
	if savedRecorder != nil {
		_, ex := model.EntClient.WebHookRecord.UpdateOneID(savedRecorder.ID).
			SetStartTime(startTime).
			SetResponseStatus(res.StatusCode).
			SetEndTime(time.Now()).
			SetResponseBody(string(body)).
			Save(ctx)
		logrus.Infoln("saved ttttttt", ex, res.StatusCode)
		if ex != nil {
			sentry.CaptureException(ex)
			logrus.Errorln(ex)
			span.RecordError(ex)
		}
	}

	if res.StatusCode >= 400 {
		sentry.CaptureException(errors.New(string(body)))
		logrus.Errorln(res.Status, string(body))

		command, _ := http2curl.GetCurlCommand(req)
		logrus.Infoln(command, string(buf))
	}
	logrus.Infoln("webhook trigged", res.StatusCode)
}
