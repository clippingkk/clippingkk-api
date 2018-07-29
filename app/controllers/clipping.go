package controllers

import (
	"strconv"

	"git.annatarhe.com/kindle-viewer/api/app/model"
	"git.annatarhe.com/kindle-viewer/api/app/utils"
	"github.com/revel/revel"
)

type Clipping struct {
	*revel.Controller
}

// GetByUser will return clippings that created by the user
func (c *Clipping) GetByUser() revel.Result {
	uid, _ := strconv.ParseInt(c.Params.Route.Get("id"), 10, 64)
	take, _ := strconv.Atoi(c.Params.Query.Get("take"))
	from, _ := strconv.Atoi(c.Params.Query.Get("from"))

	user := model.User{
		ID: uid,
	}

	clippings, err := user.Clippings(take, from)

	if err != nil {
		return c.RenderJSON(utils.JsonOutput(500, err, nil))
	}

	return c.RenderJSON(utils.JsonOutput(200, nil, clippings))
}

// TODO
func (c *Clipping) GetIDSByUser() revel.Result {
	var ids []string
	ids = append(ids, "1")
	return c.RenderJSON(utils.JsonOutput(200, nil, ids))
}

func (c *Clipping) Create() revel.Result {
	content := c.Params.Form.Get("content")
	bookID := c.Params.Form.Get("bookId")
	pageAt := c.Params.Form.Get("pageAt")

	token := c.Request.Header.Get("jwt-token")

	jwt, err := utils.TokenParser(token)

	if err != nil {
		return c.RenderJSON(utils.JsonOutput(401, err, nil))
	}
	// TODO: check sha256 to determin the clipping has been saved or not

	userID, _ := strconv.ParseInt(jwt.ID, 10, 64)

	clipping := &model.Clipping{
		Content:   content,
		BookID:    bookID,
		PageAt:    pageAt,
		CreatedBy: userID,
	}
	if err := clipping.Create(); err != nil {
		return c.RenderJSON(utils.JsonOutput(500, err, nil))
	}
	return c.RenderJSON(utils.JsonOutput(200, nil, clipping))
}
