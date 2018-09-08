package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/model"
	"git.annatarhe.com/kindle-viewer/clippingkk-api/utils"
)

type profileWithToken struct {
	Profile model.User `json:"profile"`
	Token   string     `json:"token"`
}

type AuthHandler struct{}

func (a AuthHandler) Login(w http.ResponseWriter, req *http.Request) {
	var jsonReq map[string]string

	if err := json.NewDecoder(req.Body).Decode(&jsonReq); err != nil {
		log.Println(err)
		sendResponse(w, newJsonOutput(http.StatusBadRequest, err, nil))
		return
	}
	email := jsonReq["email"]
	pwd := jsonReq["pwd"]
	log.Println(email, pwd)

	my := &model.User{}
	err := my.Auth(email, pwd)
	if err != nil {
		sendResponse(w, newJsonOutput(http.StatusForbidden, err, nil))
		return
	}

	token, _ := utils.TokenGenerator(my.ID)
	log.Println(token)
	sendResponse(w, newJsonOutput(http.StatusOK, nil, profileWithToken{
		Profile: *my,
		Token:   token,
	}))
}

// Signup will register a new user
func (a AuthHandler) Signup(w http.ResponseWriter, req *http.Request) {
	var jsonReq map[string]string
	if err := json.NewDecoder(req.Body).Decode(&jsonReq); err != nil {
		log.Println(err)
		sendResponse(w, newJsonOutput(http.StatusBadRequest, err, nil))
		return
	}
	name := jsonReq["name"]
	email := jsonReq["email"]
	pwd := jsonReq["pwd"]
	avatar := jsonReq["avatarUrl"]

	user := &model.User{
		Name:   name,
		Email:  email,
		Pwd:    pwd,
		Avatar: avatar,
	}

	if err := user.Create(); err != nil {
		log.Println(err)
		sendResponse(w, newJsonOutput(http.StatusBadGateway, err, nil))
		return
	}

	token, err := utils.TokenGenerator(user.ID)

	if err != nil {
		sendResponse(w, newJsonOutput(http.StatusBadGateway, err, nil))
		return
	}

	sendResponse(w, newJsonOutput(http.StatusBadGateway, err, profileWithToken{
		Profile: *user,
		Token:   token,
	}))
}
