package schema

import (
	"context"
	"time"

	"github.com/clippingkk/clippingkk-api/model"
)

type createClippingsArgs struct {
	Payload []struct {
		Title     string
		Content   string
		BookID    string
		PageAt    string
		CreatedAt string
	}
}

type clippingResponse struct {
	clipping model.Clipping
}

type paginationLegacy struct {
	Limit  int32
	Offset int32
}

type createClippingsResponse struct {
	clippings []model.Clipping
}
type clippingArgs struct {
	ID int32
}

func (_ *QueryResolver) Clipping(ctx context.Context, args clippingArgs) (clippingResponse, error) {
	resp := clippingResponse{}
	c := model.Clipping{ID: int(args.ID)}
	if err := c.Load(); err != nil {
		return resp, err
	}

	resp.clipping = c

	return resp, nil
}

func (_ *QueryResolver) CreateClippings(ctx context.Context, args createClippingsArgs) ([]clippingResponse, error) {
	res := make([]clippingResponse, 0)
	userID := ctx.Value("userId").(int)

	for _, item := range args.Payload {
		t, err := time.Parse(time.RFC3339, item.CreatedAt)
		if err != nil {
			t = time.Now()
		}
		clipping := &model.Clipping{
			Title:     item.Title,
			Content:   item.Content,
			BookID:    item.BookID,
			PageAt:    item.PageAt,
			CreatedBy: int(userID),
			CreatedAt: t,
		}

		if err := clippingService.Create(clipping); err != nil {
			return res, err
		}
		res = append(res, clippingResponse{
			clipping: *clipping,
		})
	}

	return res, nil
}

type updateClippingBookId struct {
	ClippingID int32
	DoubanID   int32
}

func (*QueryResolver) UpdateClippingBookId(ctx context.Context, args updateClippingBookId) (clippingResponse, error) {
	res := clippingResponse{}
	c := &model.Clipping{
		ID: int(args.ClippingID),
	}
	if err := c.Load(); err != nil {
		return res, err
	}

	if err := c.UpdateBookID(int(args.DoubanID)); err != nil {
		return res, err
	}

	res.clipping = *c
	return res, nil
}

func (c clippingResponse) ID() int32 {
	return int32(c.clipping.ID)
}
func (c clippingResponse) Title() string {
	return c.clipping.Title
}
func (c clippingResponse) Content() string {
	return c.clipping.Content
}
func (c clippingResponse) BookID() string {
	return c.clipping.BookID
}
func (c clippingResponse) PageAt() string {
	return c.clipping.PageAt
}
func (c clippingResponse) CreatedAt() string {
	return c.clipping.CreatedAt.Format(time.RFC3339)
}
