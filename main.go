package main

import (
	"time"

	aliUtils "github.com/aliyun/alibaba-cloud-sdk-go/sdk/utils"
	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/handler"
	"github.com/clippingkk/clippingkk-api/worker"
	raven "github.com/getsentry/raven-go"
	"github.com/kataras/iris/v12"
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
	app.Run(iris.Addr(config.APIPort))
	// app.Run(iris.Addr(config.APIPort), iris.WithoutServerError(iris.ErrServerClosed))
}
