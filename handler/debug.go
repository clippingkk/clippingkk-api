package handler

import (
	"net/http"
	"time"

	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/gin-gonic/gin"
)

type debugTokenQuery struct {
	ID int `form:"id" binding:"required"`
}

func debugTokenHandler(c *gin.Context) {
	var query debugTokenQuery

	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{
			ErrorCode:    http.StatusBadRequest,
			ErrorMessage: err.Error(),
		})
		return
	}

	_, err := model.EntClient.User.Get(c.Request.Context(), query.ID)
	if err != nil {
		status := http.StatusInternalServerError
		if ent.IsNotFound(err) {
			status = http.StatusNotFound
		}

		c.JSON(status, errorResponse{
			ErrorCode:    status,
			ErrorMessage: err.Error(),
		})
		return
	}

	token, err := utils.TokenGenerator(query.ID, time.Now().Add(time.Hour*24*180))
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, commentResponse{
		Status: http.StatusOK,
		Msg:    "",
		Data: gin.H{
			"token": token,
		},
	})
}
