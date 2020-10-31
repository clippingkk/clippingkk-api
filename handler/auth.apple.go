package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type appleUserResponse struct {
	Name struct {
		FirstName string `form:"fistName"`
		LastName  string `form:"lastName"`
	} `form:"name"`
	Email string `form:"email"`
}

type loginByApplePayload struct {
	Code    string            `form:"code" binding:"required"`
	IDToken string            `form:"id_token" binding:"required"`
	State   string            `form:"state" binding:"required"`
	User    appleUserResponse `form:"user"`
}

func LoginByApple(c *gin.Context) {
	var q loginByApplePayload
	if err := c.Bind(&q); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{
			ErrorCode:    http.StatusBadRequest,
			ErrorMessage: err.Error(),
		})
		return
	}

	resp, err := appleService.DoAuth(q.Code, false)

	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	logrus.Println(resp)

	c.JSON(http.StatusNotImplemented, errorResponse{
		ErrorCode:    http.StatusNotImplemented,
		ErrorMessage: "NotImplemented",
	})
}
