package handler

import (
	"net/http"
	"net/url"
	"regexp"

	"github.com/clippingkk/clippingkk-api/model"
	"github.com/gin-gonic/gin"
	"github.com/medivhzhan/weapp/v3"
	"github.com/sirupsen/logrus"
)

var wechatService = model.NewWechatService()

type getQrocdePayload struct {
	Scene     string `form:"scene" binding:"required"`
	Page      string `form:"page" binding:"required"`
	IsHyaline bool   `form:"isHyaline"`
	Width     int    `form:"width"`
	// like `rgb(0,255,0)`
	Color string `form:"color"`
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

	qrcodeColor := weapp.Color{
		R: "0",
		G: "0",
		B: "0",
	}
	if q.Color != "" {
		r := regexp.MustCompile(`rgb\( *(\d{1,3}), *(\d{1,3}), *(\d{1,3})\)`)
		colorStr, err := url.QueryUnescape(q.Color)
		if err != nil {
			c.JSON(http.StatusInternalServerError, errorResponse{
				ErrorCode:    http.StatusInternalServerError,
				ErrorMessage: err.Error(),
			})
			return
		}
		result := r.FindStringSubmatch(colorStr)
		if len(result) != 4 {
			c.AbortWithStatusJSON(http.StatusBadRequest, errorResponse{
				ErrorCode:    http.StatusBadRequest,
				ErrorMessage: "color invalid",
			})
			return
		}
		logrus.Infoln("mp qrcode.color: ", q.Color, result)

		qrcodeColor = weapp.Color{
			R: result[1],
			G: result[2],
			B: result[3],
		}
	}

	page, err := url.QueryUnescape(q.Page)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	body, contentType, err := wechatService.GetQRCode(
		q.Scene,
		page,
		q.IsHyaline,
		q.Width,
		qrcodeColor,
	)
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
