package main

import (
	"net/http"
	"time"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/config"
	"git.annatarhe.com/kindle-viewer/clippingkk-api/handler"
	aliUtils "github.com/aliyun/alibaba-cloud-sdk-go/sdk/utils"
	"github.com/kataras/iris"
)

type handlerFunc func(w http.ResponseWriter, r *http.Request) (int, interface{}, error)

func main() {

	aliUtils.LoadLocationFromTZData = func(name string, data []byte) (*time.Location, error) {
		return time.LoadLocation("Local")
	}
	aliUtils.TZData = []byte("mock data")
	app := handler.GetApp()
	app.Run(iris.Addr(config.APIPort), iris.WithoutServerError(iris.ErrServerClosed))
}
