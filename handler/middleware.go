package handler

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

const xBasicAESKey = "27fa3e2b4bb2a"

var xIVStr = "091DD8C6AE176803467822616FC7F35E"

type xBasicAuthResponse struct {
	ID int `json:"id"`
	// 1615209157268
	// 时间戳
	CreatedAt int64 `json:"createdAt"`
}

// xAuthBasic 在其他服务使用该后端时，需要验证鉴权，通过生成的临时 aes 通过服务
// 通过了会在 header 里面塞 authorization 方便下一个 normal 鉴权通过
func xAuthBasic(c *gin.Context) {
	basicAuthToken := c.GetHeader("X-Basic")

	if basicAuthToken == "" {
		c.Next()
		return
	}

	authToken, err := hex.DecodeString(basicAuthToken)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse{
			ErrorCode:    http.StatusUnauthorized,
			ErrorMessage: err.Error(),
		})
		return
	}

	key := getKeyFromText(xBasicAESKey)
	basicAuthResponse, err := decrypt(key, authToken)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse{
			ErrorCode:    http.StatusUnauthorized,
			ErrorMessage: err.Error(),
		})
		return
	}

	var authResponse xBasicAuthResponse
	if err := json.Unmarshal(bytes.TrimSpace(bytes.Trim(basicAuthResponse, "\x0e")), &authResponse); err != nil {
		logrus.Errorln(err)
		c.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse{
			ErrorCode:    http.StatusUnauthorized,
			ErrorMessage: err.Error(),
		})
		return
	}

	createdAt := time.Unix(int64(authResponse.CreatedAt/1000), 0)

	// 过期则失败
	if createdAt.Add(5 * time.Minute).Before(time.Now()) {
		c.AbortWithStatusJSON(http.StatusForbidden, errorResponse{
			ErrorCode:    http.StatusForbidden,
			ErrorMessage: "expired",
		})
		return
	}

	token, err := utils.TokenGenerator(authResponse.ID, time.Now().Add(time.Hour))
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse{
			ErrorCode:    http.StatusUnauthorized,
			ErrorMessage: err.Error(),
		})
		return
	}

	c.Request.Header.Add("Authorization", "Bearer "+token)
}

// normalAuthMiddleware 正常的鉴权服务. jwt
func normalAuthMiddleware(c *gin.Context) {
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
	} else {
		c.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse{
			ErrorCode:    http.StatusUnauthorized,
			ErrorMessage: "unauthorized",
		})
		return
	}

	c.Set("userId", userID)
	c.Next()
}
