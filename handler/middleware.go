package handler

import (
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/gin-gonic/gin"
)

const xBasicAESKey = "27fa3e2b4bb2a"

type xBasicAuthResponse struct {
	ID int `json:"id"`
	// 1615209157268
	// 时间戳
	CreatedAt int `json:"createdAt"`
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

	var authResponse xBasicAuthResponse

	if json.Unmarshal(basicAuthResponse, &authResponse); err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse{
			ErrorCode:    http.StatusUnauthorized,
			ErrorMessage: err.Error(),
		})
		return
	}

	createdAt := time.Unix(int64(authResponse.CreatedAt/1000), 0)

	// 过期则失败
	if createdAt.Add(5 * time.Minute).Before(time.Now()) {
		c.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse{
			ErrorCode:    http.StatusUnauthorized,
			ErrorMessage: err.Error(),
		})
		return
	}

	token, err := utils.TokenGenerator(authResponse.ID)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse{
			ErrorCode:    http.StatusUnauthorized,
			ErrorMessage: err.Error(),
		})
		return
	}

	c.Request.Header.Add("Authorization", token)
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
	}

	c.Set("userId", userID)
	c.Next()
}
