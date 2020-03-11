package handler

import (
	"net/http"

	"github.com/clippingkk/clippingkk-api/model"
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/mvc"
)

type MPHandler struct {
	Ctx           iris.Context
	WechatService model.WechatService
}

func (m MPHandler) GetQrcode() mvc.Response {
	scene := m.Ctx.URLParam("scene")
	page := m.Ctx.URLParam("page")
	isHyaline, err := m.Ctx.URLParamBool("isHyaline")

	if err != nil {
		return mvc.Response{
			Code:   http.StatusBadRequest,
			Object: NewJSONOutput(http.StatusBadRequest, err, nil),
		}
	}
	width := m.Ctx.URLParamIntDefault("width", 120)

	body, contentType, err := m.WechatService.GetQRCode(scene, page, isHyaline, width)

	if err != nil {
		return mvc.Response{
			Code:   http.StatusInternalServerError,
			Object: NewJSONOutput(http.StatusInternalServerError, err, nil),
		}
	}

	return mvc.Response{
		Code:        http.StatusOK,
		ContentType: contentType,
		Content:     body,
	}
}
