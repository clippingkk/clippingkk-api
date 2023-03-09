package model

import (
	"context"
	"fmt"

	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/stripe/stripe-go/v74"
	"github.com/stripe/stripe-go/v74/checkout/session"
	"github.com/stripe/stripe-go/v74/customer"
	"github.com/stripe/stripe-go/v74/ephemeralkey"
	"github.com/stripe/stripe-go/v74/paymentintent"
)

const (
	ClippingKKPeriumPrice int64 = int64(999)
)

type StripeService interface {
	GetPaymentIntent(ctx context.Context, u ent.User) (reply GetPaymentIntentReply, err error)
	GetSubscriptionPaymentIntent(ctx context.Context, priceId string, u ent.User) (*stripe.CheckoutSession, error)
}

type stripeService struct {
	// BaseURL string
	// Secret  string
	stripeVersion string
	// http://localhost:8080
	feHost string
}

const ()

func NewStripeService(secret, feHost string) StripeService {
	stripe.Key = secret
	return stripeService{
		stripeVersion: "2022-11-15",
		feHost:        feHost,
	}
}

type GetPaymentIntentReply struct {
	PaymentIntent string `json:"paymentIntent"`
	EphemeralKey  string `json:"ephemeralKey"`
	Customer      string `json:"customer"`
}

func (s stripeService) ensureCustomer(ctx context.Context, u ent.User) (string, error) {
	cid := u.StripeCustomerID
	if cid != "" {
		return cid, nil
	}
	// 没有
	params := &stripe.CustomerParams{
		Phone: stripe.String(u.Phone),
		Email: stripe.String(u.Email),
		Name:  stripe.String(u.Name),
	}
	result, err := customer.New(params)
	if err != nil {
		return "", err
	}

	err = EntClient.User.UpdateOne(&u).SetStripeCustomerID(result.ID).Exec(ctx)
	if err != nil {
		return "", err
	}
	return result.ID, nil
}

func (s stripeService) GetPaymentIntent(ctx context.Context, u ent.User) (reply GetPaymentIntentReply, err error) {
	cid, err := s.ensureCustomer(ctx, u)
	if err != nil {
		return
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
		Amount:             stripe.Int64(ClippingKKPeriumPrice),
		Customer:           stripe.String(cid),
		Currency:           stripe.String("HKD"),
		PaymentMethodTypes: []*string{stripe.String("alipay"), stripe.String("applepay")},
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

func (s stripeService) GetSubscriptionPaymentIntent(ctx context.Context, priceId string, u ent.User) (*stripe.CheckoutSession, error) {
	cid, err := s.ensureCustomer(ctx, u)
	if err != nil {
		return nil, err
	}
	checkoutSession := &stripe.CheckoutSessionParams{
		SuccessURL: stripe.String(fmt.Sprintf("%s/payment/success?sessionId={CHECKOUT_SESSION_ID}", s.feHost)),
		CancelURL:  stripe.String(fmt.Sprintf("%s/payment/canceled", s.feHost)),
		Customer:   stripe.String(cid),
		Mode:       stripe.String(string(stripe.CheckoutSessionModeSubscription)),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			&stripe.CheckoutSessionLineItemParams{
				Price:    stripe.String(priceId),
				Quantity: stripe.Int64(1),
			},
		},
	}
	return session.New(checkoutSession)
}
