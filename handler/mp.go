package handler

import (
	"net/http"

	"github.com/clippingkk/clippingkk-api/model"
	"github.com/gin-gonic/gin"
)

var wechatService = model.NewWechatService()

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

	body, contentType, err := wechatService.GetQRCode(
		q.Scene,
		q.Page,
		q.IsHyaline,
		q.Width,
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
