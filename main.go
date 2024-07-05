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
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/evalphobia/logrus_sentry"
	"github.com/getsentry/sentry-go"
	"github.com/sirupsen/logrus"
	"github.com/uptrace/uptrace-go/extra/otellogrus"
	"github.com/uptrace/uptrace-go/uptrace"
)

var GitCommit string

func main() {
	config.Init()
	uptraceOptions := []uptrace.Option{
		uptrace.WithDSN("https://f-ObFhdXDOV2KnZUwPBaCw@api.uptrace.dev/120"),
		uptrace.WithServiceName("clippingkk"),
		uptrace.WithServiceVersion(GitCommit),
	}

	if config.IsDev {
		uptraceOptions = append(
			uptraceOptions,
			uptrace.WithMetricsDisabled(),
			uptrace.WithTracingDisabled(),
		)
	}
	uptrace.ConfigureOpentelemetry(uptraceOptions...)
	utils.Setup(GitCommit)
	db.InitRedis()
	db.InitDB()
	model.InitDB()
	logrus.SetReportCaller(true)

	rc := config.GetRuntimeConfig()

	ss := model.NewStripeService(rc.StripeSecret, rc.FeHost)
	as := model.NewAppleService(config.AppleAuthP8Secret)
	handler.Init(ss, as)
	wq := model.NewWenquService(rc.WenquToken)
	oai := model.NewPromptPalService(rc.OpenAIAPIKey)

	sentryEnv := "debug"
	if !config.IsDev {
		sentryEnv = "production"
	}

	sentry.Init(sentry.ClientOptions{
		Dsn:              rc.SentryDSN,
		Environment:      sentryEnv,
		Debug:            config.IsDev,
		Release:          GitCommit,
		EnableTracing:    true,
		ServerName:       "clippingkk",
		TracesSampleRate: 1,
	})

	schema.InitService(GitCommit)
	schema.InjectService(oai, wq, as)
	go worker.InitWorker(as)

	hook, err := logrus_sentry.NewSentryHook(config.SentryDSN, []logrus.Level{
		logrus.PanicLevel,
		logrus.FatalLevel,
		logrus.ErrorLevel,
	})

	if err != nil {
		logrus.Panicln(err)
	}
	logrus.AddHook(hook)
	logrus.AddHook(otellogrus.NewLoggingHook())

	h := handler.SetupGinRoutes()

	server := &http.Server{
		Addr:    "localhost:19654",
		Handler: h,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("listen: %s\n", err)
		}
	}()
	logrus.Infoln("server running on :19654")
	logrus.Infoln("GraphiQL: http://localhost:19654/api/v2/graphql")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logrus.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		logrus.Fatal("Server forced to shutdown:", err)
	}
	sentry.Flush(time.Second * 5)
	uptrace.Shutdown(ctx)
	db.Clean()
	model.Clean()
	logrus.Println("Server exiting")
	// app.Run(iris.Addr(config.APIPort), iris.WithoutServerError(iris.ErrServerClosed))
}
