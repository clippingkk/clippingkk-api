package model

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	pp "github.com/PromptPal/go-sdk/promptpal"
	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/go-redis/cache/v9"
	"go.opentelemetry.io/otel/attribute"
	oteltrace "go.opentelemetry.io/otel/trace"
)

type bookLite struct {
	Author      string   `json:"author"`
	Title       string   `json:"title"`
	Press       string   `json:"press"`
	Isbn        string   `json:"isbn"`
	Tags        []string `json:"tags"`
	AuthorIntro string   `json:"authorIntro"`
	Summary     string   `json:"summary,omitempty"`
}

var langMap = map[string]string{
	"zh": "Chinese",
	"ko": "Korean",
	"en": "English",
}

type PromptPalService interface {
	GetClippingSummary(ctx context.Context, ck Clipping, bk WenquBook, lang string) (string, error)
	Enhance(ctx context.Context, promptId int, bookName, passage, content string, lang string) (string, error)
	Personality(ctx context.Context, bookData []WenquBook, lang string, userId *string) (string, error)
}

type promptpalService struct {
	ppClient pp.PromptPalClient
}

func NewPromptPalService(apiKey string) PromptPalService {
	oneMinute := 60 * time.Second
	c := pp.NewPromptPalClient(
		config.GetRuntimeConfig().PromptPalEndpoint,
		config.GetRuntimeConfig().PromptPalAPIToken,
		pp.PromptPalClientOptions{
			Timeout: &oneMinute,
		},
	)

	return promptpalService{
		ppClient: c,
	}
}

func (o promptpalService) GetClippingSummary(ctx context.Context, ck Clipping, bk WenquBook, lang string) (reply string, err error) {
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

func (o promptpalService) Enhance(ctx context.Context, promptId int, bookName, passage, content string, lang string) (string, error) {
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

func (o promptpalService) Personality(ctx context.Context, bookData []WenquBook, lang string, userId *string) (string, error) {
	tracer := ctx.Value(OtelTracerKey).(oteltrace.Tracer)
	_, span := tracer.Start(ctx, "openai.personality")
	defer span.End()

	if len(bookData) == 0 {
		return "", nil
	}

	books := "[\n"
	for _, b := range bookData {
		bl := bookLite{
			Author:      b.Author,
			Title:       b.Title,
			Press:       b.Press,
			Isbn:        b.Isbn,
			Tags:        b.Tags,
			AuthorIntro: b.AuthorIntro,
			Summary:     b.Summary,
		}
		bb, err := json.MarshalIndent(bl, "", "  ")
		if err != nil {
			return "", err
		}
		books += string(bb) + "\n"
	}

	books += "]"

	resp, err := o.ppClient.Execute(
		ctx,
		string(CKPromptPersonalityPredictOfReadingBooks),
		CKPromptPersonalityPredictOfReadingBooksVariables{
			Lang:  langMap[lang],
			Books: books,
		},
		userId,
	)

	if err != nil {
		return "", err
	}

	reply := resp.ResponseMessage
	span.SetAttributes(attribute.Int("token", resp.ResponseTokenCount))
	return reply, nil
}
