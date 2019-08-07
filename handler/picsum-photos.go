package handler

import (
	"github.com/kataras/iris"
	"github.com/kataras/iris/mvc"
	"github.com/sirupsen/logrus"
	"net/http"
)

type PicsumPhotoshHandler struct {
	Ctx           iris.Context
}

func (p PicsumPhotoshHandler) Get() mvc.Result {
	path := p.Ctx.Request().URL.RawPath
	query := p.Ctx.Request().URL.RawQuery

	logrus.Println(path, query)

	return mvc.Response{
		Code: http.StatusOK,
		Content: []byte("heelo"),
	}
}