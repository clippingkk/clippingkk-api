package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	brotli "github.com/anargu/gin-brotli"
	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	sentrygin "github.com/getsentry/sentry-go/gin"
	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/timeout"
	"github.com/gin-gonic/gin"
	"github.com/newrelic/go-agent/v3/integrations/nrgin"
	"github.com/newrelic/go-agent/v3/integrations/nrlogrus"
	"github.com/newrelic/go-agent/v3/newrelic"
	"github.com/sirupsen/logrus"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"

	"go.opentelemetry.io/otel/attribute"
	oteltrace "go.opentelemetry.io/otel/trace"
)

var appleService model.AppleService
var stripeService model.StripeService

type errorResponse struct {
	ErrorCode    int    `json:"code"`
	ErrorMessage string `json:"error"`
}

type commentResponse struct {
	Status int    `json:"status"`
	Msg    string `json:"msg"`
	Data   any    `json:"data"`
}

type listResponse struct {
	Count int         `json:"count"`
	Data  interface{} `json:"data"`
}

type graphqlRequestPayload struct {
	Query         string                 `json:"query"`
	OperationName string                 `json:"operationName"`
	Variables     map[string]interface{} `json:"variables"`
}

func timeoutMiddleware(duration time.Duration) gin.HandlerFunc {
	return timeout.New(
		timeout.WithTimeout(duration),
		timeout.WithResponse(func(c *gin.Context) {
			c.JSON(http.StatusRequestTimeout, errorResponse{
				ErrorCode:    http.StatusRequestTimeout,
				ErrorMessage: "request timeout",
			})
		}),
	)
}

// SetupGinRoutes will return a gin engine with routes
func SetupGinRoutes() *gin.Engine {
	rc := config.GetRuntimeConfig()
	app, err := newrelic.NewApplication(
		newrelic.ConfigAppName("clippingkk-api"),
		newrelic.ConfigLicense(rc.NewRelicKey),
		newrelic.ConfigEnabled(!rc.IsDev),
		nrlogrus.ConfigStandardLogger(),
	)
	if err != nil {
		logrus.Panicln(err)
	}
	h := gin.New()
	if config.GetRuntimeConfig().Debug {
		h.Use(gin.Logger())
	}
	h.Use(gin.Recovery())

	h.Use(nrgin.Middleware(app))
	h.Use(brotli.Brotli(brotli.DefaultCompression))
	h.Use(otelgin.Middleware("clippingkk"))
	h.Use(sentrygin.New(sentrygin.Options{
		Repanic: true,
	}))
	h.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:1234",
			"https://clippingkk.annatarhe.com",
			"https://konzert.annatarhe.com",
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowHeaders:     []string{"Origin", "Authorization", "Content-Type", "X-Basic", "sentry-trace", "baggage", "x-accept-language"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		AllowOriginFunc: func(origin string) bool {
			return true
		},
		MaxAge: 12 * time.Hour,
	}))

	h.GET("/probe", func(c *gin.Context) {
		c.JSON(http.StatusNoContent, gin.H{})
	})

	h.GET("/api/v2/graphql", GraphqlPlaygroundHandler)
	h.POST("/api/v2/graphql", timeoutMiddleware(3*time.Minute), xAuthBasic, func(c *gin.Context) {
		realIP := c.Request.Header.Get("X-Forwarded-For")
		lng := c.Request.Header.Get("X-Accept-Language")
		if lng == "" {
			lng = c.Request.Header.Get("Accept-Language")
		}
		if strings.Contains(lng, ",") {
			lng = strings.Split(lng, ",")[0]
		}
		hub := sentrygin.GetHubFromContext(c)
		userID := 0
		authorization := c.Request.Header.Get("Authorization")

		authorizationValues := strings.Split(authorization, " ")

		if len(authorizationValues) == 2 {
			token := authorizationValues[1]
			if authorizationValues[0] == "X-CLI" {
				cliToken, err := decodeUidFromCliRequest(token)
				if err != nil {
					c.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse{
						ErrorCode:    http.StatusUnauthorized,
						ErrorMessage: err.Error(),
					})
					return
				}
				token = cliToken
			}
			content, err := utils.TokenParser(token)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse{
					ErrorCode:    http.StatusUnauthorized,
					ErrorMessage: err.Error(),
				})
				return
			}
			userID = content.ID
			// TODO: check if user is permium
		}

		t, ok := c.Get(model.OtelTracerKey)
		if !ok {
			logrus.Errorln("no otel")
		}

		ctxx := context.WithValue(c.Request.Context(), model.OtelTracerKey, t)
		// legacy
		ctx := context.WithValue(ctxx, "userId", userID)
		ctx = context.WithValue(ctx, "lang", lng)
		ctx = context.WithValue(ctx, model.GinGraphQLContextKey, model.GinGraphQLContextType{
			IP:     realIP,
			UserID: userID,
		})
		tracer, _ := ctx.Value(model.OtelTracerKey).(oteltrace.Tracer)
		var params graphqlRequestPayload

		_, span := tracer.Start(ctx, "bind")
		err := c.Bind(&params)
		span.End()
		if err != nil {
			hub.CaptureException(err)
			c.AbortWithStatusJSON(http.StatusBadRequest, errorResponse{
				ErrorCode:    http.StatusBadRequest,
				ErrorMessage: err.Error(),
			})
			return
		}

		_, execSpan := tracer.Start(ctx, "schema.execute")
		response := s.Exec(ctx, params.Query, params.OperationName, params.Variables)

		execSpan.SetAttributes(attribute.String("operationName", params.OperationName))
		execSpan.SetAttributes(attribute.Int("userId", userID))
		defer execSpan.End()
		// set error code from resolver error
		if len(response.Errors) > 0 {
			firstErr := response.Errors[0]
			hub.CaptureException(firstErr)
			execSpan.RecordError(firstErr)
			code := firstErr.Extensions["code"]
			if code != nil {
				cd, ok := code.(int)
				if ok {
					c.Status(cd)
				}
			}
		}
		responseJSON, err := json.Marshal(response)
		if err != nil {
			execSpan.RecordError(err)
			hub.CaptureException(err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{
				ErrorCode:    http.StatusInternalServerError,
				ErrorMessage: err.Error(),
			})
			return
		}

		c.Writer.Header().Set("Content-Type", "application/json")
		c.Writer.Write(responseJSON)
	})
	h.GET("/api/v2/config", func(c *gin.Context) {
		c.JSON(http.StatusOK, commentResponse{
			Status: http.StatusOK,
			Msg:    "",
			Data: map[string]interface{}{
				"cdn": "https://ck-cdn.annatarhe.cn",
			},
		})
	})
	h.POST("/api/v2/pp-validation", ppValidationHandler)
	h.GET("/api/picsum-photos/*subPath", getLoremPhotosImage)
	h.POST("/api/v2/apple/notification", AuthByAppleNotification)
	h.GET("/api/v2/auth/verify", signupDoubleCheck)
	h.GET("/api/v1/mp/qrcode", xAuthBasic, normalAuthMiddleware, GetQRCode)
	// h.GET("/api/v1/mp/qrcode", GetQRCode)
	h.POST(
		"/api/v1/misc/upload",
		timeoutMiddleware(time.Minute*5),
		normalAuthMiddleware,
		postUploadImage,
	)

	h.GET("/api/v2/weread/login", normalAuthMiddleware, WereadLogin)
	h.POST("/api/v2/weread/login", normalAuthMiddleware, WereadGetLoginInfo)

	h.POST("/api/v2/payment-sheet", normalAuthMiddleware, paymentSheetHandler)
	h.POST("/api/v2/payment-subscription", normalAuthMiddleware, paymentSubscriptionHandler)
	h.GET("/api/v2/payment-order-info", normalAuthMiddleware, paymentOrderInfo)

	if config.GetRuntimeConfig().Debug {
		debugAPI := h.Group("/api/v1/debug")
		debugAPI.GET("/token", debugTokenHandler)
	}

	paymentAPI := h.Group("/api/v2/payment")
	paymentAPI.DELETE("/subscription/cancel", normalAuthMiddleware, paymentSubscriptionCancelHandler)

	h.POST("/api/v2/stripe/webhooks", stripeWebhookHandler)

	h.GET("/api/rss/user/:uid/clippings", rssUserRecentClippings)
	return h
}

func Init(ss model.StripeService, as model.AppleService) {
	stripeService = ss
	appleService = as
}
