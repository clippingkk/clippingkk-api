//go:generate go-bindata -ignore=\.go -pkg=schema -o=bindata.go ./...
package schema

import (
	"bytes"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/model"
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

func String() string {
	buf := bytes.Buffer{}
	for _, name := range AssetNames() {
		b, _ := Asset(name)
		buf.Write(b)

		// Add a newline if the file does not end in a newline.
		if len(b) > 0 && b[len(b)-1] != '\n' {
			buf.WriteByte('\n')
		}
	}

	return buf.String()
}

func InitService() {
	userService = model.NewUserService(db.DB)
	mailService = model.NewMailService()
	clippingsService = model.NewClippingService()
	wechatService = model.NewWechatService()
	commentService = model.NewCommentService()
	imageService = model.NewImageService()
}
