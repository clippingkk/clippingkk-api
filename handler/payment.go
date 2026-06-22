package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/ent/order"
	"github.com/clippingkk/clippingkk-api/ent/user"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v86"
	"github.com/stripe/stripe-go/v86/checkout/session"
	"github.com/stripe/stripe-go/v86/invoice"
	"github.com/stripe/stripe-go/v86/subscription"
	"github.com/stripe/stripe-go/v86/webhook"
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

type subscriptionCancelArgs struct {
	SubscriptionID string `json:"subscriptionId"`
}

func paymentSubscriptionCancelHandler(c *gin.Context) {
	uid := c.GetInt("userId")

	var args subscriptionCancelArgs
	if err := c.Bind(&args); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, errorResponse{
			ErrorCode:    http.StatusBadRequest,
			ErrorMessage: err.Error(),
		})
		return
	}

	count, err := model.
		EntClient.
		Order.
		Query().
		Where(order.SubscriptionID(args.SubscriptionID)).
		Where(order.HasUserWith(user.ID(uid))).
		Count(c.Request.Context())

	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	if count == 0 {
		c.AbortWithStatusJSON(http.StatusForbidden, errorResponse{
			ErrorCode:    http.StatusForbidden,
			ErrorMessage: "subscription may not belongs to you",
		})
		return
	}

	sub, err := subscription.Cancel(args.SubscriptionID, nil)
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
		Data:   sub,
	})

}

type paymentSubscriptionArgs struct {
	PriceID string `json:"priceId"`
}

func paymentSubscriptionHandler(c *gin.Context) {
	uid := c.GetInt("userId")

	u, err := model.EntClient.User.Get(c.Request.Context(), uid)

	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, errorResponse{
			ErrorCode:    http.StatusBadRequest,
			ErrorMessage: err.Error(),
		})
		return
	}

	var args paymentSubscriptionArgs
	if err := c.Bind(&args); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, errorResponse{
			ErrorCode:    http.StatusBadRequest,
			ErrorMessage: err.Error(),
		})
		return
	}

	sess, err := stripeService.GetSubscriptionPaymentIntent(c.Copy().Request.Context(), args.PriceID, *u)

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
		Data: map[string]string{
			"checkoutUrl": sess.URL,
		},
	})
}

func paymentOrderInfo(c *gin.Context) {
	sessionID := c.Query("sessionId")
	if sessionID == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, errorResponse{
			ErrorCode:    http.StatusBadRequest,
			ErrorMessage: "sessionId required",
		})
		return
	}

	sess, err := session.Get(sessionID, nil)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	u, err := model.
		EntClient.
		User.
		Query().
		Where(user.StripeCustomerID(sess.Customer.ID)).
		Only(c.Copy().Request.Context())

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
		Data: map[string]any{
			"uid":    u.ID,
			"amount": sess.AmountTotal,
			// `paid`, `unpaid`, or `no_payment_required`
			"paymentStatus": sess.PaymentStatus,
		},
	})
}

func stripeWebhookHandler(c *gin.Context) {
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

		// stripe-go v86 removed PaymentIntent.Invoice from the struct, so read
		// the invoice id from the raw event payload and fetch it explicitly.
		var piInvoiceRef struct {
			Invoice string `json:"invoice"`
		}
		if err := json.Unmarshal(event.Data.Raw, &piInvoiceRef); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, errorResponse{
				ErrorCode:    http.StatusBadRequest,
				ErrorMessage: err.Error(),
			})
			return
		}
		if piInvoiceRef.Invoice == "" {
			c.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{
				ErrorCode:    http.StatusInternalServerError,
				ErrorMessage: "invoice not found",
			})
			return
		}
		inv, err := invoice.Get(piInvoiceRef.Invoice, nil)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{
				ErrorCode:    http.StatusInternalServerError,
				ErrorMessage: err.Error(),
			})
			return
		}
		handled := onPaymentSucceeeded(c, orderCustomer, *inv)

		if !handled {
			c.JSON(http.StatusOK, commentResponse{
				Status: http.StatusOK,
				Msg:    "",
				Data:   "success",
			})
		}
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

	if event.Type == "checkout.session.completed" {
		c.JSON(http.StatusOK, commentResponse{
			Status: http.StatusOK,
			Msg:    "",
			Data:   event.Type,
		})
		return
	}

	if event.Type == "invoice.paid" {
		var pi stripe.Invoice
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

		onPaymentSucceeeded(c, orderCustomer, pi)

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
			SetSku("premium").
			SetStripeCustomerID(orderCustomer.ID).
			SetAmount(float32(pi.AmountPaid)).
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

		logrus.Infoln(o)

		c.JSON(http.StatusOK, commentResponse{
			Status: http.StatusOK,
			Msg:    "",
			Data:   event.Type,
		})
		return
	}

	c.AbortWithStatusJSON(http.StatusNotImplemented, errorResponse{
		ErrorCode:    http.StatusNotImplemented,
		ErrorMessage: "Unhandled event type: " + string(event.Type),
	})
}

// the result means `handled or not`
func onPaymentSucceeeded(c *gin.Context, orderCustomer *stripe.Customer, pi stripe.Invoice) bool {
	tx, err := model.EntClient.Tx(c.Request.Context())
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return true
	}

	u, err := tx.
		User.
		Query().
		Where(user.StripeCustomerID(orderCustomer.ID)).
		Only(c)
	if err != nil {
		tx.Rollback()
		c.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return true
	}

	orderCreator := tx.Order.Create().
		SetOrderID(pi.ID).
		SetSku("premium").
		SetStripeCustomerID(orderCustomer.ID).
		SetAmount(float32(pi.AmountPaid)).
		SetCurrency(string(pi.Currency)).
		SetOrderCreatedAt(time.Unix(int64(pi.Created), 0)).
		SetUser(u)

	if pi.Parent != nil &&
		pi.Parent.SubscriptionDetails != nil &&
		pi.Parent.SubscriptionDetails.Subscription != nil {
		orderCreator = orderCreator.SetSubscriptionID(pi.Parent.SubscriptionDetails.Subscription.ID)
	}

	o, err := orderCreator.
		Save(c)
	if err != nil {
		tx.Rollback()
		c.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return true
	}

	// if payment succeeeded, update premium end date
	prevPremiumEndDate := time.Now()
	if u.PremiumEndAt != nil {
		prevPremiumEndDate = *u.PremiumEndAt
	}
	err = tx.User.
		UpdateOne(u).
		SetPremiumEndAt(prevPremiumEndDate.Add(time.Hour * 24 * 31)).
		Exec(c)

	if err != nil {
		tx.Rollback()
		c.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return true
	}

	// TODO:
	// send an confirm email
	logrus.Infoln(o)

	if err := tx.Commit(); err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return true
	}
	return false
}
