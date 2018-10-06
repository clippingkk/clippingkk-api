package main

import (
	"errors"
	"net/http"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/db"

	"github.com/kataras/iris/hero"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/middleware"

	jwt "github.com/dgrijalva/jwt-go"
	jwtmiddleware "github.com/iris-contrib/middleware/jwt"
	"github.com/kataras/iris"
	"github.com/kataras/iris/context"
	"github.com/kataras/iris/mvc"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/config"
	"git.annatarhe.com/kindle-viewer/clippingkk-api/handler"
	"git.annatarhe.com/kindle-viewer/clippingkk-api/model"
)

type handlerFunc func(w http.ResponseWriter, r *http.Request) (int, interface{}, error)

func main() {
	db.InitDB()
	db.InitRedis()
	handler.NewValidator()

	app := iris.Default()

	app.OnErrorCode(http.StatusNotFound, func(ctx iris.Context) {
		ctx.JSON(handler.NewJSONOutput(http.StatusNotFound, errors.New("url not found"), nil))
		return
	})

	jwtHandler := jwtmiddleware.New(jwtmiddleware.Config{
		ValidationKeyGetter: func(token *jwt.Token) (interface{}, error) {
			return []byte(config.JWTSecret), nil
		},
		SigningMethod: jwt.SigningMethodHS256,
		ErrorHandler: func(ctx context.Context, msg string) {
			ctx.JSON(handler.NewJSONOutput(http.StatusUnauthorized, errors.New(msg), nil))
			return
		},
	})

	userService := model.NewUserService()
	clippingService := model.NewClippingService()
	commentService := model.NewCommentService()
	mailService := model.NewMailService()
	hero.Register(userService, clippingService, commentService, mailService)

	auth := mvc.New(app.Party("/api/auth"))
	auth.Handle(new(handler.UserHandler))

	clipping := mvc.New(app.Party("/api/clippings"))
	clipping.Router.Use(jwtHandler.Serve)
	clipping.Register(middleware.AuthToken)
	clipping.Handle(new(handler.ClippingHandler))

	comment := mvc.New(app.Party("/api/comment"))
	comment.Router.Use(jwtHandler.Serve)
	comment.Register(middleware.AuthToken)
	comment.Handle(new(handler.CommentHandler))

	app.Handle(http.MethodGet, "/url/list", func(ctx iris.Context) {
		ctx.JSON(app.GetRoutes())
	})
	app.Run(iris.Addr(config.APIPort), iris.WithoutServerError(iris.ErrServerClosed))
}
