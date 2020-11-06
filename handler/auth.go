package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/garyburd/redigo/redis"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type profileWithToken struct {
	Profile model.User `json:"profile"`
	Token   string     `json:"token"`
}

func getUserRequestLimitRedisKey(fp string) string {
	return fmt.Sprintf("auth:signup:count:%s", fp)
}

func getUserIDBy(code string) string {
	return fmt.Sprintf("auth:signup:mail:%s", code)
}

// PostSignup will register a new user
// 首先根据 fp 验证是否超过两次，
// 然后进行数据库存储，
// 然后根据 user id 生成 code，之后发送注册邮件
// 注册完成后不可直接登陆，需要验证邮箱

type signupDoubleCheckQuery struct {
	Code string `json:"code" query:"code" form:"code" binding:"required"`
}

func signupDoubleCheck(c *gin.Context) {
	var q signupDoubleCheckQuery

	if err := c.Bind(&q); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{
			ErrorCode:    http.StatusBadRequest,
			ErrorMessage: err.Error(),
		})
		return
	}

	var userID int
	redisKey := getUserIDBy(q.Code)

	if err := db.Redis.Get(context.Background(), redisKey).Scan(&userID); err != nil {
		if errors.Is(err, redis.ErrNil) {
			logrus.Println("nil")
		}

		c.JSON(http.StatusForbidden, errorResponse{
			ErrorCode:    http.StatusForbidden,
			ErrorMessage: err.Error(),
		})
		return
	}

	db.Redis.Del(context.Background(), redisKey)

	u := &model.User{
		ID: userID,
	}

	if err := u.Validated(); err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	c.Redirect(http.StatusTemporaryRedirect, "https://clippingkk.annatarhe.com/auth/signin?checked=true")
}
