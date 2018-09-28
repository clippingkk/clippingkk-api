package main

import (
	"io"
	"net/http"

	"github.com/kataras/iris/hero"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/middleware"

	jwt "github.com/dgrijalva/jwt-go"
	jwtmiddleware "github.com/iris-contrib/middleware/jwt"
	"github.com/kataras/iris"
	"github.com/kataras/iris/context"
	"github.com/kataras/iris/mvc"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/config"
	"git.annatarhe.com/kindle-viewer/clippingkk-api/db"
	"git.annatarhe.com/kindle-viewer/clippingkk-api/handler"
	"git.annatarhe.com/kindle-viewer/clippingkk-api/model"
)

func HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	// A very simple health check.
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")

	// In the future we could report back on the status of our DB, or our cache
	// (e.g. Redis) by performing a simple PING, and include them in the response.
	io.WriteString(w, `{"alive": true}`)
}

type handlerFunc func(w http.ResponseWriter, r *http.Request) (int, interface{}, error)

func main() {
	app := iris.Default()
	// r := mux.NewRouter().PathPrefix("/api/").Subrouter()

	jwtHandler := jwtmiddleware.New(jwtmiddleware.Config{
		ValidationKeyGetter: func(token *jwt.Token) (interface{}, error) {
			return []byte(config.JWTSecret), nil
		},
		SigningMethod: jwt.SigningMethodHS256,
		ErrorHandler: func(ctx context.Context, msg string) {
			ctx.JSON(map[string]interface{}{
				"status": http.StatusUnauthorized,
				"msg":    msg,
				"data":   nil,
			})
			return
		},
	})

	userService := model.NewUserService()
	clippingService := model.NewClippingService()
	commentService := model.NewCommentService()
	hero.Register(userService, clippingService, commentService)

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

	db.InitDB()

	app.Handle(http.MethodGet, "/url/list", func(ctx iris.Context) {
		ctx.JSON(app.GetRoutes())
	})
	// log.Fatal(http.ListenAndServe(config.APIPort, r))
	app.Run(iris.Addr(config.APIPort), iris.WithoutServerError(iris.ErrServerClosed))
}
