package main

import (
	"net/http"

	"github.com/kataras/iris"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/config"
	"git.annatarhe.com/kindle-viewer/clippingkk-api/handler"
)

type handlerFunc func(w http.ResponseWriter, r *http.Request) (int, interface{}, error)

func main() {
	app := handler.GetApp()
	app.Run(iris.Addr(config.APIPort), iris.WithoutServerError(iris.ErrServerClosed))
}
