package controllers

import (
	jwt "github.com/dgrijalva/jwt-go"
	"github.com/revel/revel"
)

type Auth struct {
	*revel.Controller
}

func (c Auth) Login() revel.Result {

	username := c.Params.Get("username")
	pwd := c.Params.Get("password")

	// get data from db

	id := 0

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id": id,
	})

	tokenString, err := token.SignedString(revel.Config.StringDefault("app.secret", "hello"))

	if err != nil {
		return c.RenderJSON(map[string]string{
			"status": "500",
			"token":  "",
			"msg":    err.Error(),
		})
	}

	return c.RenderJSON(map[string]string{
		"status": "200",
		"token":  tokenString,
	})
}
