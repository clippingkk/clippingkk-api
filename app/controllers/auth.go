package controllers

import (
	"git.annatarhe.com/kindle-viewer/api/app/model"
	"git.annatarhe.com/kindle-viewer/api/app/utils"
	"github.com/revel/revel"
)

type Auth struct {
	*revel.Controller
}

// Login with email and pwd
func (c Auth) Login() revel.Result {
	email := c.Params.Get("email")
	pwd := c.Params.Get("password")

	my := &model.User{}
	err := my.Auth(email, pwd)
	if err != nil {
		return c.RenderJSON(utils.JsonOutput(500, err, nil))
	}

	token, err := utils.TokenGenerator(my.ID)

	if err != nil {
		return c.RenderJSON(utils.JsonOutput(500, err, nil))
	}
	my.Token = token

	return c.RenderJSON(utils.JsonOutput(200, nil, my))
}

// Signup will register a new user
func (c Auth) Signup() revel.Result {
	name := c.Params.Get("name")
	email := c.Params.Get("email")
	pwd := c.Params.Get("pwd")
	avatar := c.Params.Get("avatar")

	user := &model.User{
		Name:   name,
		Email:  email,
		Pwd:    pwd,
		Avatar: avatar,
	}

	if err := user.Create(); err != nil {
		return c.RenderJSON(utils.JsonOutput(500, err, nil))
	}

	token, err := utils.TokenGenerator(user.ID)

	if err != nil {
		return c.RenderJSON(utils.JsonOutput(500, err, nil))
	}

	user.Token = token
	return c.RenderJSON(utils.JsonOutput(200, nil, user))
}
