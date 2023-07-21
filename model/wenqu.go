package model

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"go.opentelemetry.io/otel/attribute"
	oteltrace "go.opentelemetry.io/otel/trace"
)

type WenquBook struct {
	ID          int       `json:"id"`
	Rating      float64   `json:"rating"`
	Author      string    `json:"author"`
	Pubdate     time.Time `json:"pubdate"`
	Translator  string    `json:"translator"`
	TotalPages  int       `json:"totalPages"`
	OriginTitle string    `json:"originTitle"`
	Image       string    `json:"image"`
	DoubanID    int       `json:"doubanId"`
	Title       string    `json:"title"`
	URL         string    `json:"url"`
	Press       string    `json:"press"`
	Isbn        string    `json:"isbn"`
	Tags        []string  `json:"tags"`
	AuthorIntro string    `json:"authorIntro"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	Edges       struct {
		ImageInfo struct {
			ID            int      `json:"id"`
			BlurHashValue string   `json:"blurHashValue"`
			Height        int      `json:"height"`
			Width         int      `json:"width"`
			Ratio         float64  `json:"ratio"`
			Edges         struct{} `json:"edges"`
		} `json:"imageInfo"`
	} `json:"edges"`
}

type WenquResponse struct {
	Count int         `json:"count"`
	Books []WenquBook `json:"books"`
}

type WenquService interface {
	GetBook(ctx context.Context, dbID string) (WenquBook, error)
}

type wenquService struct {
	client   *http.Client
	endpoint string
	token    string
}

func NewWenquService(token string) WenquService {
	client := &http.Client{
		Timeout: time.Second * 30,
	}
	return wenquService{
		client:   client,
		token:    token,
		endpoint: "https://wenqu.annatarhe.cn/api/v1",
	}
}

func (w wenquService) GetBook(ctx context.Context, dbID string) (resp WenquBook, err error) {
	tracer, ok := ctx.Value(OtelTracerKey).(oteltrace.Tracer)
	if ok {
		_, span := tracer.Start(ctx, "wenqu.book.get")
		span.SetAttributes(attribute.String("dbId", dbID))
		defer span.End()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/books/search?dbId=%s", w.endpoint, dbID), nil)
	if err != nil {
		return
	}

	req.Header.Add("X-Simple-Check", w.token)
	res, err := w.client.Do(req)
	if err != nil {
		return
	}

	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return
	}
	var wenquResponse WenquResponse
	err = json.Unmarshal(body, &wenquResponse)

	if err != nil {
		return
	}

	if wenquResponse.Count == 0 || len(wenquResponse.Books) == 0 {
		return
	}

	resp = wenquResponse.Books[0]
	return
}
