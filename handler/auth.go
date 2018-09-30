package handler

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/db"

	"github.com/kataras/iris"
	"github.com/satori/go.uuid"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/model"
	"git.annatarhe.com/kindle-viewer/clippingkk-api/utils"
)

type profileWithToken struct {
	Profile model.User `json:"profile"`
	Token   string     `json:"token"`
}

type UserHandler struct {
	Ctx iris.Context

	Service     model.UserService
	MailService model.MailService
}

func (h *UserHandler) PostLogin() output {
	var jsonReq map[string]string
	h.Ctx.ReadJSON(&jsonReq)
	email := jsonReq["email"]
	pwd := jsonReq["pwd"]
	u := &model.User{
		Email: email,
		Pwd:   pwd,
	}
	if err := h.Service.Auth(u); err != nil {
		return NewJSONOutput(http.StatusForbidden, err, nil)
	}

	token, _ := utils.TokenGenerator(u.ID)
	log.Println(token)
	return NewJSONOutput(http.StatusOK, nil, profileWithToken{
		Profile: *u,
		Token:   token,
	})
}

type signupUserInput struct {
	Name        string `json:"name" validate:"required,max=255,min=2"`
	Email       string `json:"email" validate:"required,email"`
	Pwd         string `json:"pwd" validate:"required,max=255,min=6"`
	AvatarURL   string `json:"avatarUrl" validate:"required,max=255,min=6"`
	FingerPrint string `json:"fp" validate:"required,max=255,min=6"`
}

func getUserRequestLimitRedisKey(fp string) string {
	return fmt.Sprintf("auth:signup:count:%s", fp)
}

func getUserIDBy(code string) string {
	return fmt.Sprintf("auth:signup:mail:%s", code)
}

// Signup will register a new user
func (h *UserHandler) PostSignup() output {
	var jsonReq signupUserInput
	h.Ctx.ReadJSON(&jsonReq)

	var fpRequestCount int
	if err := db.Redis.Get(getUserRequestLimitRedisKey(jsonReq.FingerPrint)).Scan(&fpRequestCount); err != nil {
		return NewJSONOutput(http.StatusBadGateway, err, nil)
	}

	if fpRequestCount > 3 {
		return NewJSONOutput(http.StatusTooManyRequests, errors.New("一天只能注册两次"), nil)
	}

	user := &model.User{
		Name:   jsonReq.Name,
		Email:  jsonReq.Email,
		Pwd:    jsonReq.Pwd,
		Avatar: jsonReq.AvatarURL,
	}

	if err := h.Service.Create(user); err != nil {
		log.Println(err)
		return NewJSONOutput(http.StatusBadGateway, err, nil)
	}

	token, err := utils.TokenGenerator(user.ID)

	if err != nil {
		return NewJSONOutput(http.StatusBadGateway, err, nil)
	}

	uuid, _ := uuid.NewV4()
	code := uuid.String()

	go func() {
		db.Redis.Set(getUserIDBy(code), user.ID, time.Hour*3*24)
		if err := h.MailService.Send(jsonReq.Email, code); err != nil {
			log.Println("send mail error with: ", err.Error())
		}
		log.Println("sent mail success")
	}()

	db.Redis.Incr(getUserRequestLimitRedisKey(jsonReq.FingerPrint))
	go func() {
		db.Redis.Expire(getUserRequestLimitRedisKey(jsonReq.FingerPrint), time.Hour*24)
	}()
	return NewJSONOutput(http.StatusOK, err, profileWithToken{
		Profile: *user,
		Token:   token,
	})
}
