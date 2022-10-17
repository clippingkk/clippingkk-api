package schema

import (
	"context"
	"errors"
	"time"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/go-redis/cache/v8"
)

type OTPChannel string

const (
	OTPChannelEmail OTPChannel = "Email"
)

type withCaptchaArgs struct {
	CaptchaId string
	Text      string
}

type sendOneTimePasscodeArgs struct {
	Address          string
	Channel          OTPChannel
	CfTurnstileToken string
}

func (QueryResolver) SendOneTimePasscode(ctx context.Context, args sendOneTimePasscodeArgs) (result bool, err error) {
	ctxVals := ctx.Value(model.GinGraphQLContextKey).(model.GinGraphQLContextType)

	_, err = cfTurnstile.Verify(ctx, args.CfTurnstileToken, &ctxVals.IP)
	if err != nil {
		err = errors.New("cloudflare turnstile verify failed")
		return
	}
	otp := model.GenerateRandomDigit(6)
	err = db.Cache.Set(&cache.Item{
		Ctx:   ctx,
		Key:   model.GenerateOTPKey(args.Address),
		Value: otp,
		TTL:   time.Minute * 10,
	})

	if err != nil {
		return
	}
	err = mailService.SendOneTimePasscode(args.Address, otp)
	if err != nil {
		return
	}
	result = true
	return
}
