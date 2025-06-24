package schema

import (
	"context"
	"errors"
	"time"

	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/comment"
	"github.com/clippingkk/clippingkk-api/model"
)

type commentResponse struct {
	comment *ent.Comment
}

type createCommentArgs struct {
	Cid     int32
	Content string
}

type deleteCommentArgs struct {
	ID int32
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

func (_ *QueryResolver) GetComment(ctx context.Context, args getCommentArgs) (commentResponse, error) {
	comment, err := model.EntClient.Comment.Get(ctx, int(args.ID))
	if err != nil {
		return commentResponse{}, err
	}

	return commentResponse{
		comment: comment,
	}, nil
}

func (_ *QueryResolver) GetCommentList(ctx context.Context, args getCommentListArgs) (commentListResponse, error) {
	query := model.EntClient.Comment.Query().
		Where(comment.Enabled(true)).
		Order(ent.Desc(comment.FieldCreatedAt))

	if args.Cid != nil {
		query = query.Where(comment.BelongsTo(int(*args.Cid)))
	}

	if args.Uid != nil {
		query = query.Where(comment.CreatedBy(int(*args.Uid)))
	}

	return commentListResponse{
		stat:       query,
		pagination: args.Pagination,
	}, nil
}

func (_ *QueryResolver) DeleteComment(ctx context.Context, args deleteCommentArgs) (bool, error) {
	userID := ctx.Value("userId").(int)

	// First, get the comment to verify ownership
	comment, err := model.EntClient.Comment.Get(ctx, int(args.ID))
	if err != nil {
		return false, err
	}

	// Check if the user owns this comment
	if comment.CreatedBy != userID {
		return false, errors.New("you can only delete your own comments")
	}

	// Delete the comment
	err = model.EntClient.Comment.DeleteOneID(int(args.ID)).Exec(ctx)
	if err != nil {
		return false, err
	}

	return true, nil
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

	res.Clipping = *clipping
	res.LastID = 1 << 30
	res.Limit = 1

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

type getCommentArgs struct {
	ID int32
}

type getCommentListArgs struct {
	Cid        *int32
	Uid        *int32
	Pagination *pagination
}

type commentListResponse struct {
	stat       *ent.CommentQuery
	pagination *pagination
}

func (cl commentListResponse) Count(ctx context.Context) (int32, error) {
	count, err := cl.stat.Clone().Count(ctx)
	if err != nil {
		return 0, err
	}
	return int32(count), nil
}

func (cl commentListResponse) Items(ctx context.Context) ([]commentResponse, error) {
	stat := cl.stat.Clone()
	if cl.pagination != nil {
		stat = stat.Limit(int(cl.pagination.Limit))
		if cl.pagination.LastID != nil {
			stat = stat.Where(comment.IDLT(int(*cl.pagination.LastID)))
		}
	}
	comments, err := stat.All(ctx)
	if err != nil {
		return nil, err
	}
	var result []commentResponse
	for _, c := range comments {
		result = append(result, commentResponse{
			comment: c,
		})
	}
	return result, nil
}
