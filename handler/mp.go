package handler

import (
	"net/http"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/gin-gonic/gin"
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/mvc"
)

type MPHandler struct {
	Ctx           iris.Context
	WechatService model.WechatService
}

var wechatService = model.NewWechatService(db.Redis)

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

type getQrocdePayload struct {
	Scene     string `form:"scene" binding:"required"`
	Page      string `form:"page" binding:"required"`
	IsHyaline bool   `form:"isHyaline"`
	Width     int    `form:"width"`
}

func GetQRCode(c *gin.Context) {
	var q getQrocdePayload

	if err := c.Bind(&q); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{
			ErrorCode:    http.StatusBadRequest,
			ErrorMessage: err.Error(),
		})
		return
	}

	if q.Width == 0 {
		q.Width = 120
	}

	body, contentType, err := wechatService.GetQRCode(q.Scene, q.Page, q.IsHyaline, q.Width)

	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	c.Writer.Header().Set("Content-Type", contentType)
	c.Writer.WriteHeader(http.StatusOK)
	c.Writer.Write(body)
}
