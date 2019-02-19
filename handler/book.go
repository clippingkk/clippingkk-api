package handler

import (
	"net/http"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/model"
	"github.com/kataras/iris"
)

type BookHandler struct {
	Ctx iris.Context

	UserService     model.UserService
	ClippingService model.ClippingService
	MailService     model.MailService
}

func (b *BookHandler) GetClippingsBy(id model.UserID, doubanID string) output {
	take, _ := b.Ctx.URLParamInt("take")
	from, _ := b.Ctx.URLParamInt("from")

	clippings, err := b.ClippingService.ClippingsByBook(doubanID, id, take, from)
	if err != nil {
		return NewJSONOutput(http.StatusInternalServerError, err, nil)
	}
	return NewJSONOutput(http.StatusOK, nil, clippings)
}
