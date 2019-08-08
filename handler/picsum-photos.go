package handler

import (
	"github.com/kataras/iris"
	"github.com/kataras/iris/mvc"
	"github.com/sirupsen/logrus"
	"io/ioutil"
	"net/http"
	"net/http/httputil"
	"strings"
)

type PicsumPhotoshHandler struct {
	Ctx           iris.Context
}

func (p PicsumPhotoshHandler) Get() mvc.Response {
	path := p.Ctx.Request().URL.RawPath
	query := p.Ctx.Request().URL.RawQuery
	logrus.Println(p.Ctx.Request().RequestURI)

	newPath := strings.Replace(p.Ctx.Request().RequestURI, "/api/picsum-photos", "", -1)

	logrus.Println("path: ", path, "query: ", query, "new path", newPath)

	resp, err := http.Get("https://picsum.photos" + newPath)

	d, e := httputil.DumpResponse(resp, false)

	logrus.Println(string(d), e)

	if err != nil {
		return mvc.Response {
			Code: http.StatusInternalServerError,
			Object: NewJSONOutput(http.StatusInternalServerError, err, nil),
		}
	}
	defer resp.Body.Close()

	data, err  := ioutil.ReadAll(resp.Body)

	if err != nil {
		return mvc.Response {
			Code: http.StatusInternalServerError,
			Object: NewJSONOutput(http.StatusInternalServerError, err, nil),
		}
	}

	return mvc.Response{
		Code: http.StatusOK,
		ContentType: resp.Header.Get("content-type"),
		Content: data,
	}
}