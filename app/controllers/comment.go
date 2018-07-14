package controllers

import (
	"strconv"

	"git.annatarhe.com/kindle-viewer/api/app/model"
	"git.annatarhe.com/kindle-viewer/api/app/utils"
	"github.com/revel/revel"
)

type Comment struct {
	*revel.Controller
}

// GetByClipping will return comments that belongs to this clipping
func (c *Comment) GetByClipping() revel.Result {
	cid, _ := strconv.ParseInt(c.Params.Route.Get("id"), 10, 64)
	take, _ := strconv.Atoi(c.Params.Query.Get("take"))
	from, _ := strconv.Atoi(c.Params.Query.Get("from"))

	clipping := model.Clipping{
		ID: cid,
	}

	comments, err := clipping.Comments(take, from)

	if err != nil {
		return c.RenderJSON(utils.JsonOutput(500, err, nil))
	}

	return c.RenderJSON(utils.JsonOutput(200, nil, comments))
}

func (c *Comment) Create() revel.Result {
	belongsTo, _ := strconv.ParseInt(c.Params.Form.Get("belongsTo"), 10, 64)
	content := c.Params.Form.Get("content")
	token := c.Request.Header.Get("jwt-token")
	jwt, err := utils.TokenParser(token)

	if err != nil {
		return c.RenderJSON(utils.JsonOutput(401, err, nil))
	}
	userID, _ := strconv.ParseInt(jwt.ID, 10, 64)

	comment := &model.Comment{
		Content:   content,
		BelongsTo: belongsTo,
		CreatedBy: userID,
	}
	if err := comment.Create(); err != nil {
		return c.RenderJSON(utils.JsonOutput(500, err, nil))
	}
	return c.RenderJSON(utils.JsonOutput(200, nil, comment))
}
