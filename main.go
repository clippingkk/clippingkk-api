package main

import (
	"time"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/config"
	"git.annatarhe.com/kindle-viewer/clippingkk-api/handler"
	"git.annatarhe.com/kindle-viewer/clippingkk-api/worker"
	aliUtils "github.com/aliyun/alibaba-cloud-sdk-go/sdk/utils"
	raven "github.com/getsentry/raven-go"
	"github.com/kataras/iris"
	log "github.com/sirupsen/logrus"
)

func mockAliUtils() {
	aliUtils.LoadLocationFromTZData = func(name string, data []byte) (*time.Location, error) {
		return time.LoadLocation("Local")
	}
	aliUtils.TZData = []byte("mock data")
}

func main() {
	log.SetReportCaller(true)
	mockAliUtils()
	raven.SetDSN(config.SentryDSN)
	raven.SetEnvironment("debug")
	go worker.InitWorker()
	app := handler.GetApp()
	app.Run(iris.Addr(config.APIPort), iris.WithoutServerError(iris.ErrServerClosed))
}
