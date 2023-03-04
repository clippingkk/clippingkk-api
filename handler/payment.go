package handler

import (
	"net/http"

	"github.com/clippingkk/clippingkk-api/model"
	"github.com/gin-gonic/gin"
)

func paymentSheetHandler(c *gin.Context) {
	uid := c.GetInt("userId")

	u, err := model.EntClient.User.Get(c.Request.Context(), uid)

	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	reply, err := stripeService.GetPaymentIntent(c.Copy().Request.Context(), *u)

	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, reply)
}
