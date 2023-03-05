package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/ent/user"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v74"
	"github.com/stripe/stripe-go/v74/webhook"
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

	c.JSON(http.StatusOK, commentResponse{
		Status: http.StatusOK,
		Msg:    "",
		Data:   reply,
	})
}

func stripeWebhookHandler(c *gin.Context) {
	// if err := c.BindJSON(&event); err != nil {
	// 	c.AbortWithStatusJSON(http.StatusBadRequest, errorResponse{
	// 		ErrorCode:    http.StatusBadRequest,
	// 		ErrorMessage: err.Error(),
	// 	})
	// 	return
	// }

	payload, err := io.ReadAll(c.Request.Body)
	defer c.Request.Body.Close()
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, errorResponse{
			ErrorCode:    http.StatusBadRequest,
			ErrorMessage: err.Error(),
		})
		return
	}
	endpointSecret := config.GetRuntimeConfig().StripeWebhookEndpointSecret

	event, err := webhook.ConstructEvent(
		payload,
		c.Request.Header.Get("Stripe-Signature"),
		endpointSecret,
	)

	if err != nil {
		logrus.Errorln(endpointSecret, err)
		c.AbortWithStatusJSON(http.StatusBadRequest, errorResponse{
			ErrorCode:    http.StatusBadRequest,
			ErrorMessage: err.Error(),
		})
		return
	}

	logrus.Println("got event", event)

	if event.Type == "payment_intent.succeeded" {

		var pi stripe.PaymentIntent
		if err := json.Unmarshal(event.Data.Raw, &pi); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, errorResponse{
				ErrorCode:    http.StatusBadRequest,
				ErrorMessage: err.Error(),
			})
			return
		}

		orderCustomer := pi.Customer

		if orderCustomer == nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{
				ErrorCode:    http.StatusInternalServerError,
				ErrorMessage: "customer of the order not found",
			})
			return
		}

		u, err := model.EntClient.
			User.
			Query().
			Where(user.StripeCustomerID(orderCustomer.ID)).
			Only(c)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{
				ErrorCode:    http.StatusInternalServerError,
				ErrorMessage: err.Error(),
			})
			return
		}

		o, err := model.EntClient.Order.Create().
			SetOrderID(pi.ID).
			SetSku("sku1").
			SetStripeCustomerID(orderCustomer.ID).
			SetAmount(float32(pi.Amount)).
			SetCurrency(string(pi.Currency)).
			SetUser(u).
			Save(c)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{
				ErrorCode:    http.StatusInternalServerError,
				ErrorMessage: err.Error(),
			})
			return
		}

		// TODO:
		// change the user states of premier
		// TODO:
		// send an confirm email
		logrus.Infoln(o)

		c.JSON(http.StatusOK, commentResponse{
			Status: http.StatusOK,
			Msg:    "",
			Data:   "success",
		})
		return
	}

	if event.Type == "payment_intent.processing" {
		c.JSON(http.StatusOK, commentResponse{
			Status: http.StatusOK,
			Msg:    "",
			Data:   "processing",
		})
		return
	}

	if event.Type == "payment_intent.payment_failed" {
		c.JSON(http.StatusOK, commentResponse{
			Status: http.StatusOK,
			Msg:    "",
			Data:   "failed",
		})
		return
	}

	if event.Type == "payment_intent.created" {
		c.JSON(http.StatusOK, commentResponse{
			Status: http.StatusOK,
			Msg:    "",
			Data:   event.Type,
		})
		return
	}

	c.AbortWithStatusJSON(http.StatusNotImplemented, errorResponse{
		ErrorCode:    http.StatusNotImplemented,
		ErrorMessage: "Unhandled event type: " + event.Type,
	})
}
