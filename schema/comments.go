package schema

import (
	"context"
	"errors"
	"time"

	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/model"
)

type commentResponse struct {
	comment *ent.Comment
}

type createCommentArgs struct {
	Cid     int32
	Content string
}

func (_ *QueryResolver) CreateComment(ctx context.Context, args createCommentArgs) (commentResponse, error) {
	result := commentResponse{}

	if len(args.Content) < 40 {
		return result, errors.New("content length must be longer than 40 charactors")
	}

	isOk, err := wechatService.MsgCheck(args.Content)

	if err != nil {
		return result, err
	}

	clipping := &model.Clipping{
		ID: int(args.Cid),
	}

	if err := clipping.LoadByID(clipping.ID); err != nil {
		return result, err
	}

	userID := ctx.Value("userId").(int)

	// TODO: content auditing
	comment, err := model.EntClient.Comment.Create().
		SetBelongsTo(int(args.Cid)).
		SetCreatedBy(userID).
		SetContent(args.Content).
		SetEnabled(isOk).
		SetReplyTo(-1).
		Save(ctx)

	if err != nil {
		return result, err
	}
	result.comment = comment
	return result, nil
}

func (c commentResponse) ID() int32 {
	return int32(c.comment.ID)
}
func (c commentResponse) BelongsTo() (res clippingResponse, err error) {
	clipping := &model.Clipping{
		ID: c.comment.BelongsTo,
	}

	err = clipping.LoadByID(clipping.ID)
	if err != nil {
		return res, err
	}

	res.clipping = *clipping
	res.lastID = 1 << 30
	res.limit = 1

	return
}
func (c commentResponse) Creator(ctx context.Context) (userResponse, error) {
	userID := ctx.Value("userId").(int)

	user := &model.User{
		ID: c.comment.CreatedBy,
	}
	if err := user.LoadByID(c.comment.CreatedBy); err != nil {
		return userResponse{}, err
	}

	return userResponse{
		user:          *user,
		requestUserID: userID,
	}, nil
}

func (c commentResponse) ReplyTo(ctx context.Context) (*userResponse, error) {
	if c.comment.ReplyTo == -1 {
		return nil, nil
	}
	userID := ctx.Value("userId").(int)

	user := &model.User{
		ID: c.comment.CreatedBy,
	}
	if err := user.LoadByID(c.comment.CreatedBy); err != nil {
		return nil, err
	}

	return &userResponse{
		user:          *user,
		requestUserID: userID,
	}, nil
}

func (c commentResponse) Content() string {
	return c.comment.Content
}
func (c commentResponse) Enabled() bool {
	return c.comment.Enabled
}
func (c commentResponse) CreatedAt() string {
	return c.comment.CreatedAt.Format(time.RFC3339)
}
func (c commentResponse) UpdatedAt() string {
	return c.comment.UpdatedAt.Format(time.RFC3339)
}
func (c commentResponse) DeletedAt() string {
	return c.comment.DeletedAt.Format(time.RFC3339)
}
