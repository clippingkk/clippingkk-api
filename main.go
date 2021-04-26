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
	"github.com/clippingkk/clippingkk-api/schema"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/evalphobia/logrus_sentry"
	"github.com/getsentry/sentry-go"
	"github.com/sirupsen/logrus"
)

func main() {
	db.InitRedis()
	db.InitDB()
	logrus.SetReportCaller(true)

	sentryEnv := "debug"
	if !config.IsDev {
		sentryEnv = "production"
	}

	sentry.Init(sentry.ClientOptions{
		Dsn:              config.SentryDSN,
		Environment:      sentryEnv,
		Debug:            config.IsDev,
		TracesSampleRate: 0.2,
		TracesSampler: sentry.TracesSamplerFunc(func(ctx sentry.SamplingContext) sentry.Sampled {
			return sentry.SampledTrue
		}),
	})

	schema.InitService()
	go worker.InitWorker()

	hook, err := logrus_sentry.NewSentryHook(config.SentryDSN, []logrus.Level{
		logrus.PanicLevel,
		logrus.FatalLevel,
		logrus.ErrorLevel,
	})

	if err != nil {
		logrus.Panicln(err)
	}
	logrus.AddHook(hook)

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
	logrus.Println("server running on :9654")
	logrus.Println("GraphiQL: http://localhost:9654/api/v2/graphql")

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
