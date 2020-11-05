//go:generate go-bindata -ignore=\.go -pkg=schema -o=bindata.go ./...
package schema

import (
	"bytes"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/model"
)

type QueryResolver struct{}

var userService = model.NewUserService(db.DB)
var mailService = model.NewMailService()
var clippingsService = model.NewClippingService()
var wechatService = model.NewWechatService()
var commentService = model.NewCommentService()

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
