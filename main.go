package main

import (
	"time"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/config"
	"git.annatarhe.com/kindle-viewer/clippingkk-api/handler"
	aliUtils "github.com/aliyun/alibaba-cloud-sdk-go/sdk/utils"
	"github.com/kataras/iris"
)

func mockAliUtils() {
	aliUtils.LoadLocationFromTZData = func(name string, data []byte) (*time.Location, error) {
		return time.LoadLocation("Local")
	}
	aliUtils.TZData = []byte("mock data")
}

func main() {
	mockAliUtils()
	app := handler.GetApp()
	app.Run(iris.Addr(config.APIPort), iris.WithoutServerError(iris.ErrServerClosed))
}
