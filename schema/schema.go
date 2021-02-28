package schema

import (
	"embed"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/sirupsen/logrus"
)

type QueryResolver struct{}

var userService model.UserService
var mailService model.MailService
var clippingsService model.ClippingService
var wechatService model.WechatService
var commentService model.CommentService
var imageService model.ImageService

type queryResolverPayload struct {
	Offset *int32
}

//go:embed schema.graphql types/*.graphql
var graphqlSchema embed.FS

var fileNames = []string{
	"schema.graphql",
	"types/admin.graphql",
	"types/books.graphql",
	"types/clippings.graphql",
	"types/comments.graphql",
	"types/public.graphql",
	"types/reaction.graphql",
	"types/user.graphql",
}

func String() string {
	files := make([]byte, 0)

	for _, fn := range fileNames {
		b, err := graphqlSchema.ReadFile(fn)
		if err != nil {
			logrus.Panicln(err)
		}
		files = append(files, b...)
	}

	return string(files)
}

func InitService() {
	userService = model.NewUserService(db.DB)
	mailService = model.NewMailService()
	clippingsService = model.NewClippingService()
	wechatService = model.NewWechatService()
	commentService = model.NewCommentService()
	imageService = model.NewImageService()
}
