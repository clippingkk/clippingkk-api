package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func paymentSheetHandler(c *gin.Context) {
	// c.AbortWithStatusJSON(http.StatusNotImplemented, errorResponse{
	// 	ErrorCode:    http.StatusNotImplemented,
	// 	ErrorMessage: "still in progress",
	// })
	uid := c.GetInt("userId")

	reply, err := stripeService.GetPaymentIntent(uid)

	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, reply)
}
