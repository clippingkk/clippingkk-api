package model

import (
	"strconv"

	"github.com/stripe/stripe-go/v74"
	"github.com/stripe/stripe-go/v74/client"
	"github.com/stripe/stripe-go/v74/ephemeralkey"
	"github.com/stripe/stripe-go/v74/paymentintent"
)

type StripeService interface {
	GetPaymentIntent(uid int) (reply GetPaymentIntentReply, err error)
}

type stripeService struct {
	// BaseURL string
	// Secret  string
	client        *client.API
	stripeVersion string
}

const ()

func NewStripeService(secret string) StripeService {
	stripe.Key = secret
	return stripeService{
		stripeVersion: "2020-08-27",
	}
}

type GetPaymentIntentReply struct {
	PaymentIntent string `json:"paymentIntent"`
	EphemeralKey  string `json:"ephemeralKey"`
	Customer      int    `json:"customer"`
}

func (s stripeService) GetPaymentIntent(uid int) (reply GetPaymentIntentReply, err error) {
	clippingKKPeriumPrice := int64(999)
	// params := &stripe.CustomerParams{
	// }
	uidStr := strconv.Itoa(uid)
	truthy := true

	ephemeralKey := &stripe.EphemeralKeyParams{
		Customer:      &uidStr,
		StripeVersion: &s.stripeVersion,
	}
	ek, err := ephemeralkey.New(ephemeralKey)
	if err != nil {
		return
	}
	paymentIntent := &stripe.PaymentIntentParams{
		Amount:   &clippingKKPeriumPrice,
		Customer: &uidStr,
		AutomaticPaymentMethods: &stripe.PaymentIntentAutomaticPaymentMethodsParams{
			Enabled: &truthy,
		},
	}
	pi, err := paymentintent.New(paymentIntent)
	if err != nil {
		return
	}

	reply.Customer = uid
	reply.EphemeralKey = ek.Secret
	reply.PaymentIntent = pi.ClientSecret
	return
}
