package schema

import (
	"encoding/json"
	"time"

	"github.com/clippingkk/clippingkk-api/ent"
)

type webhookRecordItem struct {
	wh *ent.WebHookRecord
}

func (w webhookRecordItem) ID() int32 {
	return int32(w.wh.ID)
}

func (w webhookRecordItem) RequestMethod() string {
	return w.wh.RequestMethod
}

func (w webhookRecordItem) RequestUrl() string {
	return w.wh.RequestUrl
}

func (w webhookRecordItem) RequestHeaders() string {
	pl, err := json.Marshal(w.wh.RequestHeaders)
	if err != nil {
		return ""
	}
	return string(pl)
}

func (w webhookRecordItem) RequestBody() string {
	return w.wh.RequestBody
}

func (w webhookRecordItem) RequestIP() string {
	return w.wh.RequestIP
}

func (w webhookRecordItem) ResponseStatus() int32 {
	return int32(w.wh.ResponseStatus)
}

func (w webhookRecordItem) ResponseHeaders() string {
	pl, err := json.Marshal(w.wh.ResponseHeaders)
	if err != nil {
		return ""
	}
	return string(pl)
}

func (w webhookRecordItem) ResponseBody() string {
	return w.wh.ResponseBody
}

func (w webhookRecordItem) StartTime() string {
	return w.wh.StartTime.Format(time.RFC3339Nano)
}

func (w webhookRecordItem) EndTime() string {
	return w.wh.EndTime.Format(time.RFC3339Nano)
}

func (w webhookRecordItem) ErrorMessage() string {
	return w.wh.ErrorMessage
}
