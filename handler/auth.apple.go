package handler

import (
	"net/http"

	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/externalaccount"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/getsentry/sentry-go"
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

	resp, err := appleService.DoWebAuth(q.Code)

	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	pea, err := model.EntClient.
		ExternalAccount.
		Query().
		Where(externalaccount.AppleUnique(resp.Unique)).
		Only(c.Request.Context())

	if err != nil && !ent.IsNotFound(err) {
		sentry.CaptureException(err)
		c.JSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	var theUser ent.User

	// 创建用户
	if err != nil {
		err = nil
		tx, err := model.EntClient.Tx(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, errorResponse{
				ErrorCode:    http.StatusInternalServerError,
				ErrorMessage: err.Error(),
			})
			return
		}

		u, e := tx.User.Create().
			SetName(resp.Email).
			SetEmail(resp.Email).
			SetPwd("sign in with apple").
			SetAvatar("").
			SetChecked(true).
			Save(c.Request.Context())

		if e != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, errorResponse{
				ErrorCode:    http.StatusInternalServerError,
				ErrorMessage: e.Error(),
			})
			return
		}

		_, e = tx.
			ExternalAccount.
			Create().
			SetAppleUnique(resp.Unique).
			SetUserId(u.ID).
			Save(c.Request.Context())
		if e != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, errorResponse{
				ErrorCode:    http.StatusInternalServerError,
				ErrorMessage: e.Error(),
			})
			return
		}

		err = tx.Commit()
		if err != nil {
			c.JSON(http.StatusInternalServerError, errorResponse{
				ErrorCode:    http.StatusInternalServerError,
				ErrorMessage: err.Error(),
			})
			return
		}
		theUser = *u
	} else {
		u, err := model.EntClient.User.Get(c.Request.Context(), pea.UserId)
		if err != nil {
			c.JSON(http.StatusInternalServerError, errorResponse{
				ErrorCode:    http.StatusInternalServerError,
				ErrorMessage: err.Error(),
			})
			return
		}
		theUser = *u
	}

	logrus.Println(resp, theUser)

	c.JSON(http.StatusNoContent, nil)

	// c.JSON(http.StatusNotImplemented, errorResponse{
	// 	ErrorCode:    http.StatusNotImplemented,
	// 	ErrorMessage: "NotImplemented",
	// })
}

func AuthByAppleNotification(c *gin.Context) {
	// TODO: https://developer.apple.com/documentation/sign_in_with_apple/processing_changes_for_sign_in_with_apple_accounts

	c.JSON(http.StatusOK, gin.H{
		"ok": true,
	})
}
