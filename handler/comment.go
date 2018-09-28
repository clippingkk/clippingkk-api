package handler

import (
	"net/http"

	"github.com/kataras/iris"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/model"
)

type CommentHandler struct {
	Ctx             iris.Context
	CommentService  model.CommentService
	ClippingService model.ClippingService
	UserService     model.UserService
}

// GetByClipping will return comments that belongs to this clipping
func (h *CommentHandler) GetCommentBy(clippingId int64) output {
	take, _ := h.Ctx.URLParamInt("take")
	from, _ := h.Ctx.URLParamInt("from")

	comments, err := h.ClippingService.Comments(clippingId, take, from)

	if err != nil {
		return newJSONOutput(http.StatusBadGateway, err, nil)
	}
	return newJSONOutput(http.StatusOK, nil, comments)
}

type localCommentType struct {
	BelongsTo int64  `json:"belongsTo"`
	Content   string `json:"content"`
}

func (h *CommentHandler) Create(jwtUid int64) output {
	var postComment localCommentType

	h.Ctx.ReadJSON(&postComment)

	comment := &model.Comment{
		Content:   postComment.Content,
		BelongsTo: postComment.BelongsTo,
		CreatedBy: jwtUid,
	}

	if err := h.CommentService.Create(comment); err != nil {
		return newJSONOutput(http.StatusBadGateway, err, nil)
	}
	return newJSONOutput(http.StatusOK, nil, comment)
}
