package model

import (
	"context"
	"errors"
	"fmt"
	"time"

	pp "github.com/PromptPal/go-sdk/promptpal"
	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/go-redis/cache/v9"
	"github.com/otiai10/openaigo"
	"go.opentelemetry.io/otel/attribute"
	oteltrace "go.opentelemetry.io/otel/trace"
)

var langMap = map[string]string{
	"zh": "Chinese",
	"ko": "Korean",
	"en": "English",
}

type OpenAIService interface {
	GetClippingSummary(ctx context.Context, ck Clipping, bk WenquBook, lang string) (string, error)
	Enhance(ctx context.Context, promptId int, bookName, passage, content string, lang string) (string, error)
}

type openAIService struct {
	client   *openaigo.Client
	ppClient pp.PromptPalClient
}

func NewOpenAIService(apiKey string) OpenAIService {
	client := openaigo.NewClient(apiKey)
	client.BaseURL = config.GetRuntimeConfig().OpenAIBaseURL
	c := pp.NewPromptPalClient(
		config.GetRuntimeConfig().PromptPalEndpoint,
		config.GetRuntimeConfig().PromptPalAPIToken,
	)

	return openAIService{
		client:   client,
		ppClient: c,
	}
}

func (o openAIService) GetClippingSummary(ctx context.Context, ck Clipping, bk WenquBook, lang string) (reply string, err error) {
	tracer, ok := ctx.Value(OtelTracerKey).(oteltrace.Tracer)
	if ok {
		_, span := tracer.Start(ctx, "openai.summary.clipping")
		span.SetAttributes(attribute.Int("id", ck.ID))
		defer span.End()
	}

	cacheKey := fmt.Sprintf("clippings:%d:aiSummary", ck.ID)
	err = db.Cache.Get(ctx, cacheKey, &reply)
	if err == nil && reply != "" {
		return
	}
	if err != nil && !errors.Is(err, cache.ErrCacheMiss) {
		return
	}
	err = nil

	resp, err := o.ppClient.Execute(
		ctx,
		string(CKPromptDescribeBookPassage),
		CKPromptDescribeBookPassageVariables{
			Lang:      langMap[lang],
			BookTitle: bk.Title,
			Author:    bk.Author,
			PbDate:    bk.Pubdate.Format(time.RFC3339),
			Url:       bk.URL,
			Passage:   ck.Content,
			Isbn:      bk.Isbn,
		},
		nil,
	)

	if err != nil {
		return "", err
	}

	reply = resp.ResponseMessage
	db.Cache.Set(&cache.Item{
		Ctx:   ctx,
		Key:   cacheKey,
		Value: reply,
		TTL:   time.Hour * 10,
	})
	return reply, nil
}

func (o openAIService) Enhance(ctx context.Context, promptId int, bookName, passage, content string, lang string) (string, error) {
	tracer := ctx.Value(OtelTracerKey).(oteltrace.Tracer)
	_, span := tracer.Start(ctx, "openai.aiEnhance")
	span.SetAttributes(attribute.Int("id", promptId))
	defer span.End()

	prompt := CKPromptCommentProfessional

	if promptId == 1 {
		prompt = CKPromptCommentProfessional
	}
	if promptId == 2 {
		prompt = CKPromptCommentsOphisticated
	}
	if promptId == 3 {
		prompt = CKPromptCommentCasual
	}

	resp, err := o.ppClient.Execute(
		ctx,
		string(prompt),
		CKPromptCommentProfessionalVariables{
			Lang:    langMap[lang],
			Book:    bookName,
			Passage: passage,
			Comment: content,
		},
		nil,
	)

	if err != nil {
		return "", err
	}

	reply := resp.ResponseMessage
	span.SetAttributes(attribute.Int("token", resp.ResponseTokenCount))
	return reply, nil
}
