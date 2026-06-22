package schema

import (
	"context"
	"time"

	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/order"
	"github.com/clippingkk/clippingkk-api/ent/user"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/stripe/stripe-go/v86"
	"github.com/stripe/stripe-go/v86/subscription"
)

type orderCategoryResponse struct {
	sub    stripe.Subscription
	orders []ent.Order
}

type orderResponse struct {
	o ent.Order
}

func (u userResponse) OrderList(ctx context.Context) (list []orderCategoryResponse, err error) {
	if u.requestUserID != u.user.ID {
		return
	}

	orders, err := model.
		EntClient.
		Order.
		Query().
		Where(order.HasUserWith(user.ID(u.user.ID))).
		Order(ent.Desc(order.FieldOrderCreatedAt)).
		All(ctx)
	if err != nil {
		return
	}

	subs := map[string]bool{}

	for _, o := range orders {
		if o.SubscriptionID == "" {
			continue
		}
		val, ok := subs[o.SubscriptionID]
		if ok && val {
			continue
		}
		subs[o.SubscriptionID] = true
		sub, err := subscription.Get(o.SubscriptionID, nil)
		if err != nil {
			return list, err
		}

		ords := make([]ent.Order, 0)

		for _, oo := range orders {
			if oo.SubscriptionID == o.SubscriptionID {
				ords = append(ords, *oo)
			}
		}

		list = append(list, orderCategoryResponse{
			sub:    *sub,
			orders: ords,
		})
	}

	return
}

func (o orderCategoryResponse) ID() string {
	return o.sub.ID
}

func (o orderCategoryResponse) SubscriptionID() string {
	return o.sub.ID
}
func (o orderCategoryResponse) Status() stripe.SubscriptionStatus {
	return o.sub.Status
}
func (o orderCategoryResponse) Orders() []orderResponse {
	list := make([]orderResponse, 0)

	for _, o := range o.orders {
		list = append(list, orderResponse{
			o: o,
		})
	}
	return list
}

func (o orderResponse) ID() int32 {
	return int32(o.o.ID)
}
func (o orderResponse) OrderID() string {
	return o.o.OrderID
}
func (o orderResponse) Sku() string {
	return o.o.Sku
}
func (o orderResponse) SubscriptionID() string {
	return o.o.SubscriptionID
}
func (o orderResponse) OrderCreatedAt() string {
	if o.o.OrderCreatedAt == nil {
		return time.Time{}.Format(time.RFC3339)
	}
	return o.o.OrderCreatedAt.Format(time.RFC3339)
}
func (o orderResponse) Amount() float64 {
	return float64(o.o.Amount)
}
func (o orderResponse) Currency() string {
	return o.o.Currency
}
