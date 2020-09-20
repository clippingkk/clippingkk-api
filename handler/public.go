package handler

import (
	"net/http"

	"github.com/clippingkk/clippingkk-api/model"
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/mvc"
	"github.com/sirupsen/logrus"
)

type PublicAPIHandler struct {
	Ctx         iris.Context
	BookService model.BookService
	UserService model.UserService
}

type getTopResponse struct {
	Users []model.User `json:"users"`
	Books []model.Book `json:"books"`
}

func (p *PublicAPIHandler) GetTop() mvc.Response {
	logrus.Println(p.BookService)
	books, err := p.BookService.Top(uint8(10))

	if err != nil {
		return mvc.Response{
			Code:   http.StatusInternalServerError,
			Object: NewJSONOutput(http.StatusInternalServerError, err, nil),
		}
	}

	users, err := p.UserService.Top(uint8(10))

	if err != nil {
		return mvc.Response{
			Code:   http.StatusInternalServerError,
			Object: NewJSONOutput(http.StatusInternalServerError, err, nil),
		}
	}

	return mvc.Response{
		Code: http.StatusOK,
		Object: NewJSONOutput(http.StatusOK, nil, getTopResponse{
			Users: *users,
			Books: *books,
		}),
	}
}
