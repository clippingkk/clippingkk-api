package model

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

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
	client *openaigo.Client
}

func NewOpenAIService(apiKey string) OpenAIService {
	client := openaigo.NewClient(apiKey)
	client.BaseURL = config.GetRuntimeConfig().OpenAIBaseURL
	return openAIService{
		client: client,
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

	d := map[string]string{
		"book_title":        bk.Title,
		"book_author":       bk.Author,
		"book_publish_date": bk.Pubdate.Format(time.RFC3339),
		"book_url":          bk.URL,
		"book_isbn":         bk.Isbn,
		"passage":           ck.Content,
	}

	jsonContent, _ := json.Marshal(d)

	request := openaigo.ChatCompletionRequestBody{
		Model: "gpt-3.5-turbo",
		Messages: []openaigo.ChatMessage{
			{Role: "system", Content: "You are a knowledgeable and highly educated assistant with extensive reading experience. I will provide you with a JSON file containing information about the book I am reading and the passage I would like to understand. Your task is to help me explain it in a clear and concise manner"},
			{Role: "system", Content: fmt.Sprintf("You have to translate all your answer to %s", langMap[lang])},
			{Role: "user", Content: string(jsonContent)},
		},
	}
	response, err := o.client.Chat(ctx, request)

	if err != nil {
		return "", err
	}

	if len(response.Choices) == 0 {
		return "", nil
	}

	reply = response.Choices[0].Message.Content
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

	prompt, ok := prompts[promptId]
	if !ok {
		return "", errors.New("prompt not found")
	}

	enhanceContent := map[string]string{
		"comment": content,
	}

	if bookName != "" {
		enhanceContent["book"] = bookName
	}

	if passage != "" {
		enhanceContent["passage"] = passage
	}

	jsonContent, _ := json.Marshal(enhanceContent)

	request := openaigo.ChatCompletionRequestBody{
		Model: "gpt-3.5-turbo",
		Messages: []openaigo.ChatMessage{
			{Role: "system", Content: prompt},
			{Role: "system", Content: fmt.Sprintf("You need translate all your answers to the language: %s", langMap[lang])},
			{Role: "user", Content: string(jsonContent)},
		},
	}
	response, err := o.client.Chat(ctx, request)

	if err != nil {
		return "", err
	}

	if len(response.Choices) == 0 {
		return "", nil
	}

	reply := response.Choices[0].Message.Content
	span.SetAttributes(attribute.Int("token", response.Usage.TotalTokens))
	return reply, nil
}
