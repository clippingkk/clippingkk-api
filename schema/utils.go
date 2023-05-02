package schema

import (
	"context"
	"errors"
	mathRand "math/rand"
	"net/http"
	"time"

	"github.com/clippingkk/clippingkk-api/model"
)

const letterBytes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func randString(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = letterBytes[mathRand.Int63()%int64(len(letterBytes))]
	}
	return string(b)
}

func isPremium(ctx context.Context) error {
	userID := ctx.Value("userId").(int)

	if userID == 0 {
		return NewGraphQLHttpError(http.StatusUnauthorized, errors.New("401, not logged in"))
	}

	ui, err := model.EntClient.User.Get(ctx, userID)
	if err != nil {
		return err
	}
	if ui.PremiumEndAt == nil || ui.PremiumEndAt.Before(time.Now()) {
		return NewGraphQLHttpError(http.StatusPaymentRequired, errors.New("payment required"))
	}
	return nil
}
