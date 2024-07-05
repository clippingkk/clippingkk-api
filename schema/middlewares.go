package schema

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/model"
)

func middlewareAI(ctx context.Context) (err error) {
	userID := ctx.Value("userId").(int)

	if userID <= 0 {
		err = NewGraphQLHttpError(http.StatusUnauthorized, errors.New("user not found"))
		return
	}

	// only 10 request for 1 user
	// TODO: check with payment
	reqCount, err := db.Redis.Incr(ctx, fmt.Sprintf("openai:%d:req:count", userID)).Result()
	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}

	ui, err := model.EntClient.User.Get(ctx, userID)
	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}

	// only 10 request for 1 free user
	// allow unlimited requests for premium user
	if reqCount > 10 {
		if ui.PremiumEndAt == nil || ui.PremiumEndAt.Before(time.Now()) {
			err = NewGraphQLHttpError(http.StatusPaymentRequired, errors.New("payment required"))
			return
		}
	}

	return nil
}
