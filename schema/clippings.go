package schema

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/clipping"
	"github.com/clippingkk/clippingkk-api/ent/noun"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/getsentry/sentry-go"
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

type clippingListArgs struct {
	Uid        int32
	Pagination *pagination
}

type clippingListResponse struct {
	stat       *ent.ClippingQuery
	pagination *pagination
}

func (QueryResolver) ClippingList(ctx context.Context, args clippingListArgs) (result clippingListResponse) {
	stat := model.EntClient.Clipping.Query().
		Where(clipping.Visible(true)).
		Where(clipping.CreatedBy(int(args.Uid))).
		Order(ent.Desc(clipping.FieldID))
	result.stat = stat
	result.pagination = args.Pagination
	return
}

func (c clippingListResponse) Count(ctx context.Context) (result int32, err error) {
	count, err := c.stat.Clone().Count(ctx)
	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return 0, err
	}
	result = int32(count)
	return
}

func (c clippingListResponse) Items(ctx context.Context) (result []clippingResponse, err error) {
	stat := c.stat.Clone()
	if c.pagination != nil {
		stat = stat.Limit(int(c.pagination.Limit))
		if c.pagination.LastID != nil {
			stat = stat.Where(clipping.IDLT(int(*c.pagination.LastID)))
		}
	}

	clippings, err := stat.All(ctx)
	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}
	for _, c := range clippings {
		mc := &model.Clipping{}
		mc.From(c)
		result = append(result, clippingResponse{
			Clipping: *mc,
			Limit:    20,
			LastID:   1 << 30,
		})
	}
	return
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

type nounLite struct {
	ID   int    `json:"id"`
	Noun string `json:"noun"`
}

func extractNounIDsFromClippingContent(content string, words []nounLite) []int {
	var result []int
	for _, word := range words {
		if strings.Contains(content, word.Noun) {
			result = append(result, word.ID)
		}
	}
	return result
}

func (QueryResolver) CreateClippings(ctx context.Context, args createClippingsArgs) ([]clippingResponse, error) {
	res := make([]clippingResponse, 0)
	userID := ctx.Value("userId").(int)
	if err := ensureLoggedIn(ctx); err != nil {
		return res, NewGraphQLHttpError(http.StatusForbidden, err)
	}

	var nounTempList []nounLite

	err := model.
		EntClient.
		Noun.
		Query().
		Where(noun.ScopeIn(0)).
		Select(noun.FieldID, noun.FieldNoun).
		Scan(ctx, &nounTempList)
	if err != nil {
		return res, NewGraphQLHttpError(http.StatusInternalServerError, err)
	}

	visible := true

	if args.Visible != nil {
		visible = *args.Visible
	}
	// 如果已经有同名的书，这里更新书的 id
	// and title.length > 3

	var css []*model.Clipping

	for _, item := range args.Payload {
		t, err := time.Parse(time.RFC3339, item.CreatedAt)
		if err != nil {
			t = time.Now()
		}

		prevBookID, err := getPerviousBookID(ctx, item)
		if err != nil {
			logrus.Warnln(err)
		}

		nounIds := extractNounIDsFromClippingContent(item.Content, nounTempList)

		clipping := &model.Clipping{
			Title:     utils.TrimChineseComma(item.Title),
			Content:   utils.TrimChineseComma(item.Content),
			BookID:    prevBookID,
			PageAt:    item.PageAt,
			CreatedBy: int(userID),
			Visible:   visible,
			Source:    (&model.Clipping{}).SourceToInt(item.Source),
			CreatedAt: t,
			Nouns:     nounIds,
		}

		css = append(css, clipping)
	}
	err = clippingService.Create(ctx, css...)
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
	onCreateClippingsHook(ctx, userID, clippingsDataset)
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
