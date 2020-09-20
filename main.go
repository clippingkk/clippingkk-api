package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/handler"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/worker"
	raven "github.com/getsentry/raven-go"
	"github.com/sirupsen/logrus"
)

func mockAliUtils() {
	//aliUtils.LoadLocationFromTZData = func(name string, data []byte) (*time.Location, error) {
	//	return time.LoadLocation("Local")
	//}
	//aliUtils.TZData = []byte("mock data")
}

func main() {
	db.InitRedis()
	db.InitDB()
	logrus.SetReportCaller(true)
	mockAliUtils()
	raven.SetDSN(config.SentryDSN)
	raven.SetEnvironment("debug")
	go worker.InitWorker()
	// app := handler.GetApp()
	// app.Run(iris.Addr(config.APIPort))

	h := handler.SetupGinRoutes()

	server := &http.Server{
		Addr:    "0.0.0.0:9654",
		Handler: h,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("listen: %s\n", err)
		}
	}()

	quit := make(chan os.Signal)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logrus.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	db.Clean()
	model.Clean()
	if err := server.Shutdown(ctx); err != nil {
		logrus.Fatal("Server forced to shutdown:", err)
	}
	logrus.Println("Server exiting")
	// app.Run(iris.Addr(config.APIPort), iris.WithoutServerError(iris.ErrServerClosed))
}
