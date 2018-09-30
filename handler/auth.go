package handler

import (
	"log"
	"net/http"

	"github.com/kataras/iris"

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

// Signup will register a new user
func (h *UserHandler) PostSignup() output {
	var jsonReq map[string]string
	h.Ctx.ReadJSON(&jsonReq)

	name := jsonReq["name"]
	email := jsonReq["email"]
	pwd := jsonReq["pwd"]
	avatar := jsonReq["avatarUrl"]
	log.Println(jsonReq)

	user := &model.User{
		Name:   name,
		Email:  email,
		Pwd:    pwd,
		Avatar: avatar,
	}

	if err := h.Service.Create(user); err != nil {
		log.Println(err)
		return NewJSONOutput(http.StatusBadGateway, err, nil)
	}

	token, err := utils.TokenGenerator(user.ID)

	if err != nil {
		return NewJSONOutput(http.StatusBadGateway, err, nil)
	}
	return NewJSONOutput(http.StatusOK, err, profileWithToken{
		Profile: *user,
		Token:   token,
	})
}
