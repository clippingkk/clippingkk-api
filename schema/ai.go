package schema

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/model"
)

type aiEnhanceResponse struct {
	content string
}

type aiEnhanceArgs struct {
	PromptId   int32
	Content    string
	BookName   *string
	ClippingId *int32
}

func isUserPremium(ui *ent.User) bool {
	return ui.PremiumEndAt != nil && ui.PremiumEndAt.After(time.Now())
}

func (QueryResolver) AIEnhanceComment(ctx context.Context, args aiEnhanceArgs) (res aiEnhanceResponse, err error) {
	userID := ctx.Value("userId").(int)
	lang := ctx.Value("lang").(string)

	if userID == 0 {
		err = NewGraphQLHttpError(http.StatusUnauthorized, errors.New("user not found"))
		return
	}

	// only 10 request for 1 user
	// TODO: check with payment
	reqCount, err := db.Redis.Incr(ctx, fmt.Sprintf("openai:%d:req:count", userID)).Result()
	if err != nil {
		return
	}

	ui, err := model.EntClient.User.Get(ctx, userID)
	if err != nil {
		return
	}

	// only 10 request for 1 free user
	// allow unlimited requests for premium user
	if reqCount > 10 {
		if !isUserPremium(ui) {
			err = NewGraphQLHttpError(http.StatusPaymentRequired, errors.New("payment required"))
			return
		}
	}

	if len(args.Content) < 4 {
		err = NewGraphQLHttpError(http.StatusBadRequest, errors.New("AI can only work that content more than 4 characters"))
		return
	}

	if len(args.Content) > 2048 {
		err = NewGraphQLHttpError(http.StatusBadRequest, errors.New("AI can only work that content less than 2048 characters"))
		return
	}

	bookName := ""
	if args.BookName != nil {
		bookName = *args.BookName
	}

	clippingContent := ""

	if args.ClippingId != nil {
		cid := *args.ClippingId
		clipping, err := model.EntClient.Clipping.Get(ctx, int(cid))
		if err != nil {
			return res, err
		}
		if !clipping.Visible && clipping.CreatedBy != userID {
			err = NewGraphQLHttpError(http.StatusForbidden, errors.New("clipping not visible"))
			return res, err
		}

		clippingContent = clipping.Content
	}

	result, err := promptpalService.Enhance(ctx, int(args.PromptId), bookName, clippingContent, args.Content, lang)
	if err != nil {
		return
	}
	res.content = result
	return
}

func (a aiEnhanceResponse) Content() string {
	return a.content
}
