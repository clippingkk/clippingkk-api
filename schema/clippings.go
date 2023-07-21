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
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/getsentry/sentry-go"
	"github.com/go-redis/cache/v9"
	"github.com/sirupsen/logrus"
)

type clippingInput struct {
	Title     string
	Content   string
	BookID    string
	PageAt    string
	CreatedAt string
	Source    *string
}

type createClippingsArgs struct {
	Payload []clippingInput
	Visible *bool
}

type clippingResponse struct {
	Clipping model.Clipping
	Limit    int
	LastID   int
}

type paginationLegacy struct {
	Limit  int32
	Offset int32
}

type pagination struct {
	Limit  int32
	LastID *int32
}

type createClippingsResponse struct {
	clippings []model.Clipping
}
type clippingArgs struct {
	ID         int32
	Pagination *pagination
}

func (QueryResolver) Clipping(ctx context.Context, args clippingArgs) (clippingResponse, error) {
	resp := clippingResponse{
		Limit:  20,
		LastID: 1 << 30,
	}

	if args.Pagination != nil {
		resp.Limit = int(args.Pagination.Limit)
		if args.Pagination.LastID != nil {
			resp.LastID = int(*args.Pagination.LastID)
		}
	}

	c := model.Clipping{ID: int(args.ID)}
	if err := c.Load(); err != nil {
		return resp, NewGraphQLHttpError(http.StatusInternalServerError, err)
	}

	resp.Clipping = c

	return resp, nil
}

type clippingsArgs struct {
	IDs []int32
}

func (QueryResolver) Clippings(ctx context.Context, args clippingsArgs) ([]clippingResponse, error) {
	var resp []clippingResponse
	ids := make([]int, len(args.IDs))
	for i, id := range args.IDs {
		ids[i] = int(id)
	}

	cs, err := (&model.Clipping{}).Loads(ctx, ids)
	if err != nil {
		return resp, NewGraphQLHttpError(http.StatusInternalServerError, err)
	}

	for _, c := range cs {
		resp = append(resp, clippingResponse{
			Clipping: c,
			Limit:    20,
			LastID:   1 << 30,
		})
	}

	return resp, nil
}

type featuredClippingsArgs struct {
	Pagination pagination
}

type toggleClippingVisibleArgs struct {
	IDs []int32
}

func (QueryResolver) ToggleClippingVisible(ctx context.Context, args toggleClippingVisibleArgs) ([]clippingResponse, error) {
	res := make([]clippingResponse, 0)
	if err := ensureLoggedIn(ctx); err != nil {
		return res, NewGraphQLHttpError(http.StatusForbidden, err)
	}
	userID := ctx.Value("userId").(int)

	for _, id := range args.IDs {
		c := &model.Clipping{
			ID: int(id),
		}
		if err := c.LoadByID(c.ID); err != nil {
			return res, NewGraphQLHttpError(http.StatusInternalServerError, err)
		}
		if c.CreatedBy != userID {
			return res, NewGraphQLHttpError(http.StatusForbidden, errors.New("403, not the owner"))
		}
		if err := c.ToggleVisible(); err != nil {
			return res, NewGraphQLHttpError(http.StatusInternalServerError, err)
		}
		res = append(res, clippingResponse{
			Clipping: *c,
			Limit:    0,
			LastID:   1 << 30,
		})
	}

	return res, nil
}

func getPerviousBookID(ctx context.Context, item clippingInput) (string, error) {
	// TODO: add cache
	if len(item.Title) <= 3 {
		return item.BookID, nil
	}

	c, err := model.EntClient.Clipping.Query().Where(clipping.Title(item.Title)).First(ctx)
	if err != nil {
		return item.BookID, NewGraphQLHttpError(http.StatusInternalServerError, err)
	}

	return c.BookId, nil
}

func (QueryResolver) CreateClippings(ctx context.Context, args createClippingsArgs) ([]clippingResponse, error) {
	res := make([]clippingResponse, 0)
	userID := ctx.Value("userId").(int)
	if err := ensureLoggedIn(ctx); err != nil {
		return res, NewGraphQLHttpError(http.StatusForbidden, err)
	}

	visible := true

	if args.Visible != nil {
		visible = *args.Visible
	}
	// 如果已经有同名的书，这里更新书的 id
	// and title.length > 3

	var css []*model.Clipping

	// TODO: batch insert
	for _, item := range args.Payload {
		t, err := time.Parse(time.RFC3339, item.CreatedAt)
		if err != nil {
			t = time.Now()
		}

		prevBookID, err := getPerviousBookID(ctx, item)
		if err != nil {
			logrus.Warnln(err)
		}

		clipping := &model.Clipping{
			Title:     utils.TrimChineseComma(item.Title),
			Content:   utils.TrimChineseComma(item.Content),
			BookID:    prevBookID,
			PageAt:    item.PageAt,
			CreatedBy: int(userID),
			Visible:   visible,
			Source:    (&model.Clipping{}).SourceToInt(item.Source),
			CreatedAt: t,
		}

		css = append(css, clipping)
	}
	err := clippingService.Create(ctx, css...)
	if err != nil {
		return res, NewGraphQLHttpError(http.StatusInternalServerError, err)
	}
	for _, c := range css {
		res = append(res, clippingResponse{
			Clipping: *c,
		})
	}
	// if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
	// 	res = append(res, clippingResponse{
	// 		Clipping: *clipping,
	// 	})
	// 	continue
	// }
	// return res, err

	// ready for webhook
	var clippingsDataset []model.Clipping
	for _, c := range res {
		if c.Clipping.ID == 0 {
			continue
		}
		clippingsDataset = append(clippingsDataset, c.Clipping)
	}
	go onCreateClippingsHook(userID, clippingsDataset)
	err = db.Redis.Del(ctx, getBooksZSetKey(userID)).Err()
	if err != nil {
		logrus.Errorln(err)
		sentry.CaptureException(err)
	}

	return res, nil
}

type editClippingArgs struct {
	ID      int32
	Content string
}

// deleteClipping(id: Int!): Clipping!
func (QueryResolver) EditClipping(ctx context.Context, args editClippingArgs) (res clippingResponse, err error) {
	err = ensureLoggedIn(ctx)
	if err != nil {
		err = NewGraphQLHttpError(http.StatusForbidden, err)
		return
	}

	userID := ctx.Value("userId").(int)

	c, err := model.EntClient.Clipping.Get(ctx, int(args.ID))
	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}

	if c.CreatedBy != userID {
		err = NewGraphQLHttpError(http.StatusForbidden, errors.New("the clipping not belongs to you~"))
		return
	}

	nc, err := model.EntClient.Clipping.UpdateOne(c).SetContent(args.Content).Save(ctx)
	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}

	ncc := &model.Clipping{}
	ncc.From(nc)

	res.Clipping = *ncc
	res.LastID = 1 << 30
	res.Limit = 5
	return
}

type deleteClippingArgs struct {
	ID int32
}

func (QueryResolver) DeleteClipping(ctx context.Context, args deleteClippingArgs) (res clippingResponse, err error) {
	err = ensureLoggedIn(ctx)
	if err != nil {
		err = NewGraphQLHttpError(http.StatusForbidden, err)
		return
	}

	userID := ctx.Value("userId").(int)

	c, err := model.EntClient.Clipping.Get(ctx, int(args.ID))
	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}

	if c.CreatedBy != userID {
		err = NewGraphQLHttpError(http.StatusForbidden, errors.New("the clipping not belongs to you~"))
		return
	}

	if c.DeletedAt != nil {
		err = NewGraphQLHttpError(http.StatusBadRequest, errors.New("already deleted"))
		return
	}

	nc, err := model.
		EntClient.
		Clipping.
		UpdateOne(c).
		SetDeletedAt(time.Now()).
		Save(ctx)
	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}

	ncc := &model.Clipping{}
	ncc.From(nc)

	res.Clipping = *ncc
	res.LastID = 1 << 30
	res.Limit = 5
	return
}

type updateClippingBookId struct {
	ClippingID int32
	DoubanID   int32
}

func (QueryResolver) UpdateClippingBookId(ctx context.Context, args updateClippingBookId) (clippingResponse, error) {
	res := clippingResponse{}
	if err := ensureLoggedIn(ctx); err != nil {
		err = NewGraphQLHttpError(http.StatusForbidden, err)
		return res, err
	}
	userID := ctx.Value("userId").(int)
	c := &model.Clipping{
		ID: int(args.ClippingID),
	}
	if err := c.Load(); err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return res, err
	}

	if c.CreatedBy != userID {
		return res, NewGraphQLHttpError(http.StatusForbidden, errors.New("not your clipping"))
	}

	if err := c.UpdateBookID(int(args.DoubanID)); err != nil {
		return res, NewGraphQLHttpError(http.StatusInternalServerError, err)
	}

	err := db.Redis.Del(ctx, getBooksZSetKey(userID)).Err()
	if err != nil {
		logrus.Errorln(err)
		sentry.CaptureException(err)
	}

	res.Clipping = *c
	return res, nil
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
		logrus.Warnln(err)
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

	result, err = openAIService.GetClippingSummary(ctx, c.Clipping, b, lang)
	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}
	return
}
