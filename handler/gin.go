//go:generate go-bindata -ignore=\.go -pkg=handler -o=bindata.go ./...

package handler

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	sentrygin "github.com/getsentry/sentry-go/gin"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/newrelic/go-agent/v3/integrations/nrgin"
	"github.com/newrelic/go-agent/v3/integrations/nrlogrus"
	"github.com/newrelic/go-agent/v3/newrelic"
	"github.com/sirupsen/logrus"
)

var appleService = model.NewAppleService()

type plainResponse struct {
	Msg string `json:"msg"`
}

type errorResponse struct {
	ErrorCode    int    `json:"code"`
	ErrorMessage string `json:"error"`
}

type listResponse struct {
	Count int         `json:"count"`
	Data  interface{} `json:"data"`
}

type user struct {
	ID    int
	Email string
	Name  string
}

func AuthMiddleware(c *gin.Context) {
	tokenString := c.GetHeader("Authorization")

	authorizationValues := strings.Split(tokenString, " ")

	userID := 0

	if len(authorizationValues) == 2 {
		token := authorizationValues[1]
		content, err := utils.TokenParser(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse{
				ErrorCode:    http.StatusUnauthorized,
				ErrorMessage: err.Error(),
			})
			return
		}
		userID = content.ID
	}

	c.Set("userId", userID)
	c.Next()
}

// SetupGinRoutes will return a gin engine with routes
func SetupGinRoutes() *gin.Engine {
	app, err := newrelic.NewApplication(
		newrelic.ConfigAppName("clippingkk-api"),
		newrelic.ConfigLicense(config.NRKey),
		newrelic.ConfigEnabled(!config.IsDev),
		nrlogrus.ConfigStandardLogger(),
	)
	if err != nil {
		logrus.Panicln(err)
	}
	h := gin.Default()
	h.Use(nrgin.Middleware(app))
	h.Use(sentrygin.New(sentrygin.Options{}))
	h.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"https://clippings.annatarhe.com"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowHeaders:     []string{"Origin", "Authorization", "Content-Type"},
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
	h.POST("/api/v2/graphql", func(c *gin.Context) {
		token := ""
		userID := 0
		authorization := c.Request.Header.Get("Authorization")

		authorizationValues := strings.Split(authorization, " ")

		if len(authorizationValues) == 2 {
			token = authorizationValues[1]
			content, err := utils.TokenParser(token)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse{
					ErrorCode:    http.StatusUnauthorized,
					ErrorMessage: err.Error(),
				})
				return
			}
			userID = content.ID
		}

		ctx := context.WithValue(c.Request.Context(), "userId", userID)
		relayHandler.ServeHTTP(c.Writer, c.Request.WithContext(ctx))
	})
	h.GET("/api/picsum-photos/*subPath", getLoremPhotosImage)
	h.POST("/api/v2/auth/apple", LoginByApple)
	h.GET("/api/v2/auth/verify", signupDoubleCheck)
	h.GET("/api/v1/mp/qrcode", AuthMiddleware, GetQRCode)
	h.POST("/api/v1/misc/upload", AuthMiddleware, postUploadImage)

	h.GET("/api/v2/weread/login", AuthMiddleware, WereadLogin)
	h.POST("/api/v2/weread/login", AuthMiddleware, WereadGetLoginInfo)

	return h
}
