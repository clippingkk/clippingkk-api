package handler

import (
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/mvc"
	"io/ioutil"
	"net/http"
	"strings"
)

// PicsumPhotoshHandler is a reverse proxy for picsum.photos
type PicsumPhotoshHandler struct {
	Ctx iris.Context
}

// Get will return a image in picsum.photos
func (p PicsumPhotoshHandler) Get() mvc.Response {
	newPath := strings.Replace(p.Ctx.Request().RequestURI, "/api/picsum-photos", "", -1)

	resp, err := http.Get("https://picsum.photos" + newPath)

	if err != nil {
		return mvc.Response{
			Code:   http.StatusInternalServerError,
			Object: NewJSONOutput(http.StatusInternalServerError, err, nil),
		}
	}
	defer resp.Body.Close()

	data, err := ioutil.ReadAll(resp.Body)

	if err != nil {
		return mvc.Response{
			Code:   http.StatusInternalServerError,
			Object: NewJSONOutput(http.StatusInternalServerError, err, nil),
		}
	}

	return mvc.Response{
		Code:        http.StatusOK,
		ContentType: resp.Header.Get("content-type"),
		Content:     data,
	}
}
