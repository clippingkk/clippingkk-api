package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/go-redis/redis/v7"
	"github.com/jrallison/go-workers"
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/mvc"
	uuid "github.com/satori/go.uuid"
	"github.com/sirupsen/logrus"
)

type profileWithToken struct {
	Profile model.User `json:"profile"`
	Token   string     `json:"token"`
}

type UserHandler struct {
	Ctx iris.Context

	Service         model.UserService
	ClippingService model.ClippingService
	MailService     model.MailService
	GithubService   model.GithubService
	WechatService   model.WechatService
}

type loginUserInput struct {
	Email string `json:"email" validate:"required,email"`
	Pwd   string `json:"pwd" validate:"required,max=255,min=6"`
}

type signupUserInput struct {
	loginUserInput
	Name        string `json:"name" validate:"required,max=255,min=2"`
	AvatarURL   string `json:"avatarUrl" validate:"required,max=255,min=6"`
	FingerPrint string `json:"fp" validate:"required,max=255,min=6"`
}

func (h *UserHandler) PostLogin() mvc.Response {
	var jsonReq loginUserInput
	h.Ctx.ReadJSON(&jsonReq)

	if err := validate.Struct(jsonReq); err != nil {
		return mvc.Response{
			Code:   http.StatusBadRequest,
			Object: NewJSONOutput(http.StatusBadRequest, err, nil),
		}
	}

	u := &model.User{
		Email: jsonReq.Email,
		Pwd:   jsonReq.Pwd,
	}
	if err := h.Service.Auth(u); err != nil {
		return mvc.Response{
			Code:   http.StatusForbidden,
			Object: NewJSONOutput(http.StatusForbidden, err, nil),
		}
	}

	token, _ := utils.TokenGenerator(u.ID)
	logrus.Println(token, *u)

	return mvc.Response{
		Code: http.StatusOK,
		Object: NewJSONOutput(http.StatusOK, nil, profileWithToken{
			Profile: *u,
			Token:   token,
		}),
	}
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
func (h *UserHandler) PostSignup() mvc.Response {
	var jsonReq signupUserInput
	h.Ctx.ReadJSON(&jsonReq)
	if err := validate.Struct(jsonReq); err != nil {
		return mvc.Response{
			Code:   http.StatusBadRequest,
			Object: NewJSONOutput(http.StatusBadRequest, err, nil),
		}
	}

	var fpRequestCount int
	if err := db.Redis.Get(getUserRequestLimitRedisKey(jsonReq.FingerPrint)).Scan(&fpRequestCount); err == redis.Nil {
		fpRequestCount = 0
	}

	if fpRequestCount > 3 && !config.IsDev {
		return mvc.Response{
			Code:   http.StatusTooManyRequests,
			Object: NewJSONOutput(http.StatusTooManyRequests, errors.New("一天只能注册两次"), nil),
		}
	}

	user := &model.User{
		Name:   jsonReq.Name,
		Email:  jsonReq.Email,
		Pwd:    jsonReq.Pwd,
		Avatar: jsonReq.AvatarURL,
	}

	if err := h.Service.Create(user); err != nil {
		return mvc.Response{
			Code:   http.StatusInternalServerError,
			Object: NewJSONOutput(http.StatusInternalServerError, err, nil),
		}
	}

	uuid := uuid.NewV4()
	code := uuid.String()

	go func() {
		db.Redis.Set(getUserIDBy(code), user.ID, time.Hour*3*24)
		if err := h.MailService.Send(jsonReq.Email, code); err != nil {
			logrus.Println("send mail error with: ", err.Error())
		}
		logrus.Println("sent mail success")
	}()

	db.Redis.Incr(getUserRequestLimitRedisKey(jsonReq.FingerPrint))
	go db.Redis.Expire(getUserRequestLimitRedisKey(jsonReq.FingerPrint), time.Hour*24)

	logrus.Println(user.ID)
	// 24h 后如果未认证则删除账户
	jid, err := workers.EnqueueAt(worker.DESTROY_USER_IF_NOT_VALID, "Add", time.Now().Add(time.Hour*24), user.ID)
	logrus.Println("gogogo", jid, err)

	return mvc.Response{
		Code:   http.StatusOK,
		Object: NewJSONOutput(http.StatusOK, nil, user),
	}
}

func (h *UserHandler) GetVerifyBy(code string) output {
	var userID int64
	if strings.Contains(code, "&") {
		code = strings.Split(code, "&")[0]
	}
	if err := db.Redis.Get(getUserIDBy(code)).Scan(&userID); err != nil {
		if err != redis.Nil {
			logrus.Println(err)
		}
		return NewJSONOutput(http.StatusNotFound, errors.New("you should signup first"), nil)
	}
	if userID == 0 {
		return NewJSONOutput(http.StatusNotFound, errors.New("you should signup first"), nil)
	}

	go func() {
		db.Redis.Del(getUserIDBy(code))
	}()

	if err := h.Service.SessionValidated(userID); err != nil {
		return NewJSONOutput(http.StatusNotFound, err, nil)
	}
	return NewJSONOutput(http.StatusOK, nil, map[string]string{
		"msg": "good job",
	})
}

type profileResponse struct {
	User          *model.User       `json:"user"`
	ClippingCount int               `json:"clippingsCount"`
	Clippings     []*model.Clipping `json:"clippings"`
}

func (h *UserHandler) GetBy(id int64) output {
	user := &model.User{
		ID: id,
	}

	// 后续三个 db 请求可以并行
	if err := h.Service.Get(user); err != nil {
		return NewJSONOutput(http.StatusNotFound, err, nil)
	}

	count, err := h.ClippingService.HasCount(id)
	if err != nil {
		return NewJSONOutput(http.StatusBadGateway, err, nil)
	}

	headClippings, err := h.Service.Clippings(id, 5, 0)
	if err != nil {
		return NewJSONOutput(http.StatusBadGateway, err, nil)
	}

	return NewJSONOutput(http.StatusOK, nil, profileResponse{
		User:          user,
		ClippingCount: count,
		Clippings:     headClippings,
	})
}
