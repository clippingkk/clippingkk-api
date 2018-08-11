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

// TODO pagigation
func (c *Clipping) GetIDSByUser() revel.Result {
	var ids []string

	ids = append(ids, "1")
	return c.RenderJSON(utils.JsonOutput(200, nil, ids))
}

type localClippingItem struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	BookID  string `json:"bookId"`
	PageAt  string `json:"pageAt"`
}

func (c *Clipping) Create() revel.Result {
	var clippingItem localClippingItem
	c.Params.BindJSON(&clippingItem)

	token := c.Request.Header.Get("jwt-token")
	jwt, err := utils.TokenParser(token)

	if err != nil {
		return c.RenderJSON(utils.JsonOutput(401, err, nil))
	}

	userID, _ := strconv.ParseInt(jwt.ID, 10, 64)

	clipping := &model.Clipping{
		Title:     clippingItem.Title,
		Content:   clippingItem.Content,
		BookID:    clippingItem.BookID,
		PageAt:    clippingItem.PageAt,
		CreatedBy: userID,
	}
	if err := clipping.Create(userID); err != nil {
		return c.RenderJSON(utils.JsonOutput(500, err, nil))
	}
	return c.RenderJSON(utils.JsonOutput(200, nil, clipping))
}

type localClippings struct {
	Clippings []localClippingItem `json:"clippings"`
}

func (c *Clipping) MultipCreate() revel.Result {
	var data localClippings

	results := []model.Clipping{}
	c.Params.BindJSON(&data)
	token := c.Request.Header.Get("jwt-token")
	jwt, err := utils.TokenParser(token)
	if err != nil {
		return c.RenderJSON(utils.JsonOutput(401, err, nil))
	}
	userID, _ := strconv.ParseInt(jwt.ID, 10, 64)

	for _, item := range data.Clippings {
		clipping := &model.Clipping{
			Title:     item.Title,
			Content:   item.Content,
			BookID:    item.BookID,
			PageAt:    item.PageAt,
			CreatedBy: userID,
		}
		if err := clipping.Create(userID); err != nil {
			return c.RenderJSON(utils.JsonOutput(500, err, nil))
		}
		results = append(results, *clipping)
	}

	return c.RenderJSON(utils.JsonOutput(200, nil, results))

}
