package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/clippingkk/clippingkk-api/middleware"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/kataras/iris"
	"github.com/kataras/iris/mvc"
)

type SearchHandler struct {
	Ctx           iris.Context
	SearchService model.SearchService
}

type searchRequestBody struct {
	Query  string `json:"query" validate:"required,max=100,min=0"`
	Take   int    `json:"take" validate:"required,max=100,min=0"`
	Offset int    `json:"offset" validate:"required,max=65535,min=0"`
}

func (s SearchHandler) PostAll() mvc.Response {
	var body searchRequestBody

	if err := s.Ctx.ReadJSON(&body); err != nil {
		return mvc.Response{
			Code:   http.StatusBadRequest,
			Object: NewJSONOutput(http.StatusBadRequest, err, nil),
		}
	}

	if err := validate.Struct(body); err != nil {
		return mvc.Response{
			Code:   http.StatusBadRequest,
			Object: NewJSONOutput(http.StatusBadRequest, err, nil),
		}
	}

	if strings.Contains(body.Query, " ") {
		return mvc.Response{
			Code:   http.StatusBadRequest,
			Object: NewJSONOutput(http.StatusBadRequest, errors.New("complex query not support yet"), nil),
		}
	}

	uid := middleware.AuthToken(s.Ctx)

	if uid == int64(-1) {
		return mvc.Response{
			Code:   http.StatusUnauthorized,
			Object: NewJSONOutput(http.StatusUnauthorized, errors.New("auth required"), nil),
		}
	}

	books, clippings, err := s.SearchService.SimpleMineSearch(uid, body.Query, body.Take, body.Offset)

	if err != nil {
		return mvc.Response{
			Code:   http.StatusInternalServerError,
			Object: NewJSONOutput(http.StatusInternalServerError, err, nil),
		}
	}

	return mvc.Response{
		Code: http.StatusOK,
		Object: NewJSONOutput(http.StatusBadRequest, nil, map[string]interface{}{
			"books":     books,
			"clippings": clippings,
		}),
	}

}
