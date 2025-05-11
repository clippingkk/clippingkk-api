package schema

import (
	"context"
	"errors"
	"net/url"

	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/webhook"
	"github.com/clippingkk/clippingkk-api/ent/webhookrecord"
	"github.com/clippingkk/clippingkk-api/model"
)

type webHookStepEnum string

const (
	webHookStepOnCreateClippings webHookStepEnum = "onCreateClippings"
)

type webhookItemResponse struct {
	wh *ent.WebHook
}

func (u userResponse) WebHooks(ctx context.Context) (result []webhookItemResponse, err error) {
	// 只能看自己的 webhook 信息
	if !isRequesterMe(ctx, u.requestUserID) {
		return
	}

	resp, err := model.EntClient.WebHook.Query().
		Where(webhook.Owner(u.user.ID)).
		All(ctx)

	if err != nil && !ent.IsNotFound(err) {
		return
	}
	if err != nil {
		err = nil
		return
	}

	for _, x := range resp {
		result = append(result, webhookItemResponse{
			wh: x,
		})
	}
	return
}

func (w webhookItemResponse) ID() int32 {
	return int32(w.wh.ID)
}

func (w webhookItemResponse) Owner() int32 {
	return int32(w.wh.Owner)
}

func (w webhookItemResponse) Step() webHookStepEnum {
	// only support this for now
	return webHookStepOnCreateClippings
}

func (w webhookItemResponse) HookUrl() string {
	return w.wh.HookUrl
}

type createWebHookArgs struct {
	Step    webHookStepEnum
	HookUrl string
}

func (QueryResolver) CreateWebHook(ctx context.Context, args createWebHookArgs) (result webhookItemResponse, err error) {
	if err = isPremium(ctx); err != nil {
		return
	}

	userID := ctx.Value("userId").(int)

	if args.Step != webHookStepOnCreateClippings {
		err = errors.New("onCreateClippings support only")
		return
	}

	u, err := url.ParseRequestURI(args.HookUrl)
	if err != nil {
		return
	}

	resp, err := model.EntClient.WebHook.Create().
		SetOwner(userID).
		// support other webhook later
		SetStep(0).
		SetHookUrl(u.String()).
		Save(ctx)

	if err != nil {
		return
	}

	result.wh = resp
	return
}

type webhookArgs struct {
	ID int32
}

func (QueryResolver) WebHook(ctx context.Context, args webhookArgs) (result webhookItemResponse, err error) {
	if err = isPremium(ctx); err != nil {
		return
	}

	userID := ctx.Value("userId").(int)

	if args.ID == 0 {
		err = errors.New("id is required")
		return
	}

	resp, err := model.EntClient.WebHook.Query().
		Where(webhook.ID(int(args.ID))).
		Where(webhook.Owner(userID)).
		Only(ctx)

	if err != nil {
		return
	}

	result.wh = resp
	return
}

type deleteWebHookArgs struct {
	ID int32
}

func (QueryResolver) DeleteWebHook(ctx context.Context, args deleteWebHookArgs) (bool, error) {
	userID := ctx.Value("userId").(int)

	_, err := model.EntClient.WebHook.Delete().
		Where(webhook.ID(int(args.ID))).
		Where(webhook.Owner(userID)).
		Exec(ctx)

	if err != nil {
		return false, err
	}

	return true, nil
}

type webhookRecordResponse struct {
	wh *ent.WebHookRecordQuery
}

func (w webhookItemResponse) Records(ctx context.Context) (result webhookRecordResponse, err error) {
	result.wh = model.EntClient.WebHookRecord.Query().
		Where(webhookrecord.HasWebhookWith(webhook.ID(w.wh.ID)))
	return
}

func (w webhookRecordResponse) Count(ctx context.Context) (int32, error) {
	count, err := w.wh.Clone().Count(ctx)
	if err != nil {
		return 0, err
	}
	return int32(count), nil
}

func (w webhookRecordResponse) Records(ctx context.Context) (result []webhookRecordItem, err error) {
	resp, err := w.wh.Clone().All(ctx)
	if err != nil {
		return
	}
	for _, x := range resp {
		result = append(result, webhookRecordItem{
			wh: x,
		})
	}
	return
}
