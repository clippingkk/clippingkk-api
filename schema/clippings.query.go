package schema

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/clipping"
	"github.com/clippingkk/clippingkk-api/ent/comment"
	"github.com/clippingkk/clippingkk-api/ent/noun"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/go-redis/cache/v9"
	"github.com/sirupsen/logrus"
)

type clippingResponse struct {
	Clipping model.Clipping
	Limit    int
	LastID   int
}

func (c clippingResponse) ID() int32 {
	return int32(c.Clipping.ID)
}
func (c clippingResponse) Title() string {
	return c.Clipping.Title
}
func (c clippingResponse) Content() string {
	return c.Clipping.Content
}

func (c clippingResponse) RichContent(ctx context.Context) (result richContent, err error) {
	result.content = c.Clipping.Content
	segments := seg.Slice(c.Clipping.Content)

	result.segments = segments
	if len(segments) > 0 {
		nouns, err := model.EntClient.Noun.Query().
			Where(noun.NounIn(segments...)).
			All(ctx)
		if err != nil {
			err = NewGraphQLHttpError(http.StatusInternalServerError, err)
			return result, err
		}
		for _, n := range nouns {
			result.nouns = append(result.nouns, *n)
		}
	}
	return
}
func (c clippingResponse) BookID() string {
	return c.Clipping.BookID
}
func (c clippingResponse) Source() string {
	return c.Clipping.SourceToString(c.Clipping.Source)
}
func (c clippingResponse) PageAt() string {
	return c.Clipping.PageAt
}
func (c clippingResponse) CreatedAt() string {
	return c.Clipping.CreatedAt.Format(time.RFC3339)
}
func (c clippingResponse) Visible() bool {
	return c.Clipping.Visible
}

func (c clippingResponse) Creator(ctx context.Context) (result userResponse, err error) {
	userID := ctx.Value("userId").(int)
	cacheKey := getUserProfileCacheKey(c.Clipping.CreatedBy)
	var u *ent.User
	mu := &model.User{}
	err = db.Cache.Get(ctx, cacheKey, &u)
	if err != nil || u.ID == 0 {
		if !errors.Is(err, cache.ErrCacheMiss) {
			logrus.Warnln(err)
		}
		u, err = model.EntClient.User.Get(ctx, c.Clipping.CreatedBy)
		if err != nil {
			return
		}
	}

	err = nil
	mu.FromEnt(u)
	result.user = *mu
	result.requestUserID = userID
	db.Cache.Set(&cache.Item{
		Ctx:   ctx,
		Key:   cacheKey,
		Value: *u,
		TTL:   time.Hour,
	})
	return
}

func (c clippingResponse) Comments(ctx context.Context) (result []commentResponse, err error) {
	comments, err := model.EntClient.Comment.Query().
		Where(comment.BelongsTo(c.Clipping.ID)).
		Where(comment.Enabled(true)).
		Where(comment.IDLT(c.LastID)).
		Order(ent.Desc(comment.FieldID)).
		Limit(c.Limit).
		All(ctx)

	if err != nil {
		return result, err
	}

	for _, comment := range comments {
		result = append(result, commentResponse{
			comment: comment,
		})
	}

	return result, nil
}

type siblingClippingObjectResponse struct {
	userClippingStat *ent.ClippingQuery
	bookClippingStat *ent.ClippingQuery
}

func (c clippingResponse) PrevClipping(ctx context.Context) (result siblingClippingObjectResponse) {
	userID := ctx.Value("userId").(int)
	isMyOwn := userID == c.Clipping.CreatedBy
	stat := model.
		EntClient.
		Clipping.
		Query().
		Where(clipping.CreatedBy(c.Clipping.CreatedBy))

	if !isMyOwn {
		stat = stat.Where(clipping.Visible(true))
	}

	stat.Where(clipping.IDLT(c.Clipping.ID)).
		Order(ent.Desc(clipping.FieldID))

	result.userClippingStat = stat.Clone()
	result.bookClippingStat = stat.Clone().Where(clipping.BookId(c.Clipping.BookID))
	return
}

func (c clippingResponse) NextClipping(ctx context.Context) (result siblingClippingObjectResponse) {
	userID := ctx.Value("userId").(int)
	isMyOwn := userID == c.Clipping.CreatedBy
	stat := model.EntClient.Clipping.Query().
		Where(clipping.CreatedBy(c.Clipping.CreatedBy))

	if !isMyOwn {
		stat = stat.Where(clipping.Visible(true))
	}

	stat.Where(clipping.IDGT(c.Clipping.ID)).
		Order(ent.Asc(clipping.FieldID))

	result.userClippingStat = stat.Clone()
	result.bookClippingStat = stat.Clone().Where(clipping.BookId(c.Clipping.BookID))
	return
}

func (s siblingClippingObjectResponse) UserClippingID(ctx context.Context) (int32, error) {
	cid, err := s.userClippingStat.Limit(1).FirstID(ctx)

	if err != nil && !ent.IsNotFound(err) {
		return 0, err
	}
	return int32(cid), nil
}
func (s siblingClippingObjectResponse) BookClippingID(ctx context.Context) (int32, error) {
	cid, err := s.bookClippingStat.Limit(1).FirstID(ctx)

	if err != nil && !ent.IsNotFound(err) {
		return 0, err
	}
	return int32(cid), nil
}

func (c clippingResponse) AiSummary(ctx context.Context) (result string, err error) {
	userID := ctx.Value("userId").(int)
	lang := ctx.Value("lang").(string)

	if userID == 0 {
		err = NewGraphQLHttpError(http.StatusUnauthorized, errors.New("user not found"))
		return
	}

	// only 10 request for 1 user
	// TODO: check with payment
	reqCount, err := db.Redis.Incr(ctx, fmt.Sprintf("openai:%d:req:count", userID)).Result()
	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}

	ui, err := model.EntClient.User.Get(ctx, userID)
	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}

	// only 10 request for 1 free user
	// allow unlimited requests for premium user
	if reqCount > 10 {
		if ui.PremiumEndAt == nil || ui.PremiumEndAt.Before(time.Now()) {
			err = NewGraphQLHttpError(http.StatusPaymentRequired, errors.New("payment required"))
			return
		}
	}

	b, err := wenquService.GetBook(ctx, c.Clipping.BookID)
	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}

	if len(c.Clipping.Content) < 4 {
		err = NewGraphQLHttpError(http.StatusBadRequest, errors.New("AI can only work that content more than 4 characters"))
		return
	}

	if len(c.Clipping.Content) > 2048 {
		err = NewGraphQLHttpError(http.StatusBadRequest, errors.New("AI can only work that content less than 2048 characters"))
		return
	}

	result, err = promptpalService.GetClippingSummary(ctx, c.Clipping, b, lang)
	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}
	return
}

type richContent struct {
	content  string
	segments []string
	nouns    []ent.Noun
}

// type RichContent {
//   html: String!
//   plain: String!
//   segments: [String!]!
//   nouns: [Noun!]!
// }

func (c richContent) HTML() string {
	result := ""

	nounMap := make(map[string]ent.Noun)
	for _, n := range c.nouns {
		nounMap[n.Noun] = n
	}

	for _, s := range c.segments {
		n, ok := nounMap[s]

		if utils.IsWordingSymbol(s) {
			result += s
			continue
		}

		currentNounID := -1
		if ok {
			currentNounID = int(n.ID)
		}

		result += fmt.Sprintf(
			"<span data-noun-id=\"%d\" data-noun=\"%s\">%s</span>",
			currentNounID,
			s,
			s,
		)
	}

	return result
}
func (c richContent) Plain() string {
	return c.content
}
func (c richContent) Segments() []string {
	return c.segments
}

func (c richContent) Nouns(ctx context.Context) (result []nounResponse, err error) {
	for _, n := range c.nouns {
		result = append(result, nounResponse{
			data: n,
		})
	}
	return
}
