package model

import (
	"context"

	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/stripe/stripe-go/v74"
	"github.com/stripe/stripe-go/v74/customer"
	"github.com/stripe/stripe-go/v74/ephemeralkey"
	"github.com/stripe/stripe-go/v74/paymentintent"
)

const (
	ClippingKKPeriumPrice int64 = int64(999)
)

type StripeService interface {
	GetPaymentIntent(ctx context.Context, u ent.User) (reply GetPaymentIntentReply, err error)
}

type stripeService struct {
	// BaseURL string
	// Secret  string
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
	Customer      string `json:"customer"`
}

func (s stripeService) GetPaymentIntent(ctx context.Context, u ent.User) (reply GetPaymentIntentReply, err error) {
	// params := &stripe.CustomerParams{
	// }
	cid := u.StripeCustomerID
	if cid == "" {
		// 没有
		params := &stripe.CustomerParams{
			Phone: stripe.String(u.Phone),
			Email: stripe.String(u.Email),
			// PaymentMethod: stripe.String("pm_card_visa"),
			// InvoiceSettings: &stripe.CustomerInvoiceSettingsParams{
			// 	DefaultPaymentMethod: stripe.String("pm_card_visa"),
			// },
		}
		result, err := customer.New(params)
		if err != nil {
			return reply, err
		}

		err = EntClient.User.UpdateOne(&u).SetStripeCustomerID(result.ID).Exec(ctx)
		if err != nil {
			return reply, err
		}

		cid = result.ID
	}

	ephemeralKey := &stripe.EphemeralKeyParams{
		Customer:      &cid,
		StripeVersion: &s.stripeVersion,
	}
	ek, err := ephemeralkey.New(ephemeralKey)
	if err != nil {
		return
	}
	paymentIntent := &stripe.PaymentIntentParams{
		Amount:   stripe.Int64(ClippingKKPeriumPrice),
		Customer: stripe.String(cid),
		Currency: stripe.String("HKD"),
		AutomaticPaymentMethods: &stripe.PaymentIntentAutomaticPaymentMethodsParams{
			Enabled: stripe.Bool(true),
		},
	}
	pi, err := paymentintent.New(paymentIntent)
	if err != nil {
		return
	}

	reply.Customer = cid
	reply.EphemeralKey = ek.Secret
	reply.PaymentIntent = pi.ClientSecret
	return
}
