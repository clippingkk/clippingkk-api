package handler

import (
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/mvc"
)

type PublicAPIHandler struct {
	Ctx         iris.Context
	bookService model.BookService
}

func (p PublicAPIHandler) GetTop() mvc.Response {
}
