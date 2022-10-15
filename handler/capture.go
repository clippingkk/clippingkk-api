package handler

import (
	"errors"
	"net/http"

	"github.com/dchest/captcha"
	"github.com/gin-gonic/gin"
)

type captchaResponse struct {
	CaptchaID string `json:"captchaId"`
}

func captchaHandler(c *gin.Context) {
	cid := captcha.New()
	c.JSON(http.StatusOK, captchaResponse{
		CaptchaID: cid,
	})
}

type captchaImagePayload struct {
	Width  int `form:"width" binding:"lte=2048"`
	Height int `form:"height" binding:"lte=2048"`
}

func captchaImageHandler(c *gin.Context) {
	id, ok := c.Params.Get("id")
	if !ok {
		c.AbortWithStatusJSON(http.StatusBadRequest, errorResponse{
			ErrorCode:    http.StatusBadRequest,
			ErrorMessage: "id not found",
		})
		return
	}

	var p captchaImagePayload

	if err := c.BindQuery(&p); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, errorResponse{
			ErrorCode:    http.StatusBadRequest,
			ErrorMessage: err.Error(),
		})
		return
	}

	width := 240
	height := 80

	if p.Height > 0 {
		height = p.Height
	}
	if p.Width > 0 {
		width = p.Width
	}

	c.Status(http.StatusOK)
	c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Header("Pragma", "no-cache")
	c.Header("Expires", "0")
	c.Header("Content-Type", "image/png")

	err := captcha.WriteImage(c.Writer, id, width, height)
	if err == nil {
		return
	}
	status := http.StatusInternalServerError
	if errors.Is(err, captcha.ErrNotFound) {
		status = http.StatusNotFound
	}
	c.AbortWithStatusJSON(status, errorResponse{
		ErrorCode:    status,
		ErrorMessage: err.Error(),
	})
}
