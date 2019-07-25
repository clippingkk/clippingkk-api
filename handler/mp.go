package handler

import (

	"net/http"

	"github.com/clippingkk/clippingkk-api/model"
	"github.com/kataras/iris"
	"github.com/kataras/iris/mvc"
)

type MPHandler struct {
	Ctx           iris.Context
	WechatService model.WechatService
}

func (m MPHandler) GetQrcode() mvc.Response {

	scene := m.Ctx.URLParam("scene")
	page := m.Ctx.URLParam("page")
	isHyaline, _ := m.Ctx.URLParamBool("isHyaline")

	body, contentType, err := m.WechatService.GetQRCode(scene, page, isHyaline)

	if err != nil {
		return mvc.Response{
			Code: http.StatusInternalServerError,
			Object: NewJSONOutput(http.StatusInternalServerError, err, nil),
		}
	}

	return mvc.Response{
		Code: http.StatusOK,
		ContentType: contentType,
		Content: body,
	}
}
