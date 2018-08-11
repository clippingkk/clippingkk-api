package controllers

import (
	"git.annatarhe.com/kindle-viewer/api/app/model"
	"git.annatarhe.com/kindle-viewer/api/app/utils"
	"github.com/revel/revel"
)

type Auth struct {
	*revel.Controller
}

type profileWithToken struct {
	Profile model.User `json:"profile"`
	Token   string     `json:"token"`
}

// Login with email and pwd
func (c Auth) Login() revel.Result {
	var jsonReq map[string]string
	c.Params.BindJSON(&jsonReq)
	email := jsonReq["email"]
	pwd := jsonReq["pwd"]
	revel.INFO.Println(email, pwd)

	my := &model.User{}
	err := my.Auth(email, pwd)
	if err != nil {
		return c.RenderJSON(utils.JsonOutput(500, err, nil))
	}

	token, err := utils.TokenGenerator(my.ID)

	revel.INFO.Println(token, err)
	if err != nil {
		return c.RenderJSON(utils.JsonOutput(500, err, nil))
	}

	return c.RenderJSON(utils.JsonOutput(200, nil, profileWithToken{
		Profile: *my,
		Token:   token,
	}))
}

// Signup will register a new user
func (c Auth) Signup() revel.Result {
	var jsonReq map[string]string
	// name := c.Params.Get("name")
	// email := c.Params.Get("email")
	// pwd := c.Params.Get("pwd")
	// avatar := c.Params.Get("avatar")
	c.Params.BindJSON(&jsonReq)
	name := jsonReq["name"]
	email := jsonReq["email"]
	pwd := jsonReq["pwd"]
	avatar := jsonReq["avatarUrl"]
	revel.INFO.Println(name, email, pwd, avatar)

	user := &model.User{
		Name:   name,
		Email:  email,
		Pwd:    pwd,
		Avatar: avatar,
	}

	if err := user.Create(); err != nil {
		revel.INFO.Println(err.Error())
		return c.RenderJSON(utils.JsonOutput(500, err, nil))
	}

	token, err := utils.TokenGenerator(user.ID)

	if err != nil {
		return c.RenderJSON(utils.JsonOutput(500, err, nil))
	}

	return c.RenderJSON(utils.JsonOutput(200, nil, profileWithToken{
		Profile: *user,
		Token:   token,
	}))
}
