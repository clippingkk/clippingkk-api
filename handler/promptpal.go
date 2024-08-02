package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/gin-gonic/gin"
)

type temporaryTokenValidationResponse struct {
	Limit     int `json:"limit"`
	Remaining int `json:"remaining"`
}

func ppValidationHandler(c *gin.Context) {
	ua := c.Request.Header.Get("User-Agent")

	if !strings.HasPrefix(ua, "PromptPal@") {
		c.AbortWithStatusJSON(http.StatusForbidden, errorResponse{
			ErrorCode:    http.StatusBadRequest,
			ErrorMessage: "Only PromptPal Client is allowed",
		})
		return
	}

	authorization := c.Request.Header.Get("Authorization")

	authorizationValues := strings.Split(authorization, " ")

	if len(authorizationValues) != 2 {
		c.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse{
			ErrorCode:    http.StatusUnauthorized,
			ErrorMessage: "unauthorized",
		})
	}

	token := authorizationValues[1]

	content, err := utils.TokenParser(token)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse{
			ErrorCode:    http.StatusUnauthorized,
			ErrorMessage: err.Error(),
		})
		return
	}

	ui, err := model.EntClient.User.Get(c.Request.Context(), content.ID)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	// TODO: check if user is permium
	result := temporaryTokenValidationResponse{
		Limit:     1000,
		Remaining: 1000,
	}

	if ui.PremiumEndAt == nil || ui.PremiumEndAt.Before(time.Now()) {
		result.Limit = 1000
		result.Remaining = 0
	}

	c.JSON(http.StatusOK, result)
}
