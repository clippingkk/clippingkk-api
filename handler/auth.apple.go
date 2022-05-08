package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func AuthByAppleNotification(c *gin.Context) {
	// TODO: https://developer.apple.com/documentation/sign_in_with_apple/processing_changes_for_sign_in_with_apple_accounts

	c.JSON(http.StatusOK, gin.H{
		"ok": true,
	})
}
