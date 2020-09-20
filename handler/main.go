package handler

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/middleware"
	"github.com/clippingkk/clippingkk-api/model"
	jwt "github.com/dgrijalva/jwt-go"
	"github.com/getsentry/raven-go"
	"github.com/iris-contrib/middleware/cors"
	jwtmiddleware "github.com/iris-contrib/middleware/jwt"
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/mvc"
	"github.com/sirupsen/logrus"
)

func GetApp() *iris.Application {
	iris.WithPostMaxMemory(3 << 20)
	dbInstance := db.InitDB()
	db.InitRedis()
	NewValidator()

	crs := cors.New(cors.Options{
		AllowedOrigins: []string{"*"}, // allows everything, use that to change the hosts.
		AllowedMethods: []string{
			http.MethodPost,
			http.MethodGet,
			http.MethodOptions,
			http.MethodPut,
			http.MethodDelete,
		},
		AllowedHeaders: []string{
			"Authorization",
			"Content-Type",
			"X-PK-Auth",
		},
		OptionsPassthrough: false,
		AllowCredentials:   true,
		Debug:              false,
	})

	app := iris.Default()
	app.AllowMethods(iris.MethodOptions).Use(crs)
	app.Use(func(ctx iris.Context) {
		logrus.Println("is request", ctx.Method())
		if ctx.Method() == http.MethodOptions {
			ctx.StatusCode(http.StatusNoContent)
			ctx.EndRequest()
		}
		ctx.Next()
	})

	// m, err := newrelic.New(
	// 	newrelic.ConfigAppName("clippingkk-api"),
	// 	newrelic.ConfigLicense(config.NRKey),
	// )
	// if err != nil {
	// 	app.Logger().Fatal(err)
	// }
	// app.Use(m)

	app.OnErrorCode(iris.StatusNotFound, func(ctx iris.Context) {
		err := errors.New("url not found")
		raven.CaptureErrorAndWait(err, nil)
		ctx.JSON(NewJSONOutput(http.StatusNotFound, err, map[string]string{
			"message": "page not found",
		}))
		return
	})

	app.OnAnyErrorCode(func(ctx iris.Context) {
		err := errors.New(fmt.Sprintf("%s %s error", ctx.Method(), ctx.Path()))
		raven.CaptureErrorAndWait(err, nil)
	})

	app.OnErrorCode(iris.StatusInternalServerError, func(ctx iris.Context) {
		err := errors.New("server down")
		raven.CaptureErrorAndWait(err, nil)
		ctx.JSON(NewJSONOutput(http.StatusInternalServerError, err, nil))
		return
	})

	app.Get("/", func(ctx iris.Context) {
		ctx.JSON(iris.Map{
			"message": "welcome",
		})
	})

	jwtHandler := jwtmiddleware.New(jwtmiddleware.Config{
		ValidationKeyGetter: func(token *jwt.Token) (interface{}, error) {
			return []byte(config.JWTSecret), nil
		},
		SigningMethod: jwt.SigningMethodHS256,
	})

	auth := mvc.New(app.Party("/api/auth"))
	auth.Handle(new(UserHandler))

	clipping := mvc.New(app.Party("/api/clippings"))
	clipping.Router.Use(jwtHandler.Serve)
	clipping.Register(middleware.AuthToken)
	clipping.Handle(new(ClippingHandler))

	book := mvc.New(app.Party("/api/book"))
	book.Router.Use(jwtHandler.Serve)
	book.Register(middleware.AuthToken)
	book.Handle(new(BookHandler))

	comment := mvc.New(app.Party("/api/comment"))
	comment.Router.Use(jwtHandler.Serve)
	comment.Register(middleware.AuthToken)
	comment.Handle(new(CommentHandler))

	misc := mvc.New(app.Party("/api/misc"))
	misc.Handle(new(MiscHandler))

	search := mvc.New(app.Party("/api/search"))
	search.Router.Use(jwtHandler.Serve)
	search.Register(middleware.AuthToken)
	search.Handle(new(SearchHandler))

	mp := mvc.New(app.Party("/api/mp"))
	mp.Router.Use(jwtHandler.Serve)
	search.Register(middleware.AuthToken)
	mp.Handle(new(MPHandler))

	graphql := mvc.New(app.Party("/graphql"))
	graphql.Router.Use(jwtHandler.Serve)
	graphql.Register(middleware.AuthToken)
	graphql.Handle(new(GraphqlHandler))

	version := mvc.New(app.Party("/api/version"))
	version.Handle(new(VersionHandler))

	pbParty := app.Party("/api/public")

	public := mvc.New(pbParty)
	public.Router.Use(iris.Cache(time.Hour))
	public.Handle(new(PublicAPIHandler))

	picsumPhotos := mvc.New(app.Party("/api/picsum-photos/*"))
	//picsumPhotos.Router.Use(jwtHandler.Serve)
	picsumPhotos.Handle(new(PicsumPhotoshHandler))

	app.Handle(http.MethodGet, "/url/list", func(ctx iris.Context) {
		ctx.JSON(app.GetRoutes())
	})

	// var setup = func (m *mvc.Application) {

	// 	m.Configure(

	// 	)
	// }
	clippingService := model.NewClippingService()
	commentService := model.NewCommentService()
	mailService := model.NewMailService()
	versionService := model.NewVersionService(dbInstance)
	imageService := model.NewImageService()
	bookService := model.NewBookService()
	githubService := model.NewGithubService()
	userService := model.NewUserService(dbInstance)
	wechatService := model.NewWechatService(db.Redis, userService)
	searchService := model.NewSearchService()

	for _, v := range []*mvc.Application{clipping, book, comment, misc, search, mp, graphql, version, public, picsumPhotos, auth} {
		v.Register(
			userService,
			clippingService,
			commentService,
			mailService,
			versionService,
			bookService,
			imageService,
			githubService,
			wechatService,
			searchService,
		)
	}

	mvc.Configure(pbParty, func(a *mvc.Application) {
		a.Register(bookService)
	})

	return app
}
