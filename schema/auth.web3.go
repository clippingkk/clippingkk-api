package schema

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/user"
	"github.com/clippingkk/clippingkk-api/ent/web3address"
	"github.com/clippingkk/clippingkk-api/model"
)

type web3VerifyPayloadArgs struct {
	Address   string
	Signature string
	Text      string
}

type loginByWeb3Args struct {
	Payload web3VerifyPayloadArgs
}

func (QueryResolver) LoginByWeb3(ctx context.Context, args loginByWeb3Args) (resp authResponse, err error) {
	resp.isFrom3rdPart = true
	isValid, err := web3Service.VerifySignature(args.Payload.Address, args.Payload.Text, args.Payload.Signature)

	if err != nil {
		err = NewGraphQLHttpError(http.StatusBadRequest, err)
		return
	}

	if !isValid {
		err = errors.New("signature invalid")
		return
	}

	u, err := model.
		EntClient.
		User.
		Query().
		Where(
			user.HasAddressWith(
				web3address.Address(
					strings.ToLower(args.Payload.Address),
				),
			),
		).
		Where(user.DeletedAtIsNil()).
		Only(ctx)

	if ent.IsNotFound(err) {
		err = nil
		return
	}
	if err != nil {
		return
	}

	mu := &model.User{}
	mu.FromEnt(u)
	resp.user = *mu
	resp.requestUserID = u.ID
	return
}

type bindWeb3AddressArgs struct {
	Phone   *string
	Code    *string
	Payload web3VerifyPayloadArgs
}

func (QueryResolver) BindWeb3Address(ctx context.Context, args bindWeb3AddressArgs) (resp authResponse, err error) {
	isValid, err := web3Service.VerifySignature(args.Payload.Address, args.Payload.Text, args.Payload.Signature)

	if err != nil {
		return
	}

	if !isValid {
		err = errors.New("signature invalid")
		return
	}

	exist, err := model.
		EntClient.
		Web3Address.
		Query().
		Where(web3address.Address(strings.ToLower(args.Payload.Address))).
		Exist(ctx)
	if err != nil {
		return
	}

	if exist {
		err = errors.New("address already been taken")
		return
	}

	if args.Phone == nil && args.Code == nil {
		tx, err := model.EntClient.Tx(ctx)
		if err != nil {
			return resp, err
		}
		userID := ctx.Value("userId").(int)
		var uu *ent.User
		if userID == 0 {
			// 创建
			uu, err = tx.
				User.
				Create().
				SetEmail(fmt.Sprintf("web3.%s@annatarhe.com", args.Payload.Address)).
				SetName(args.Payload.Address).
				SetPhone("").
				SetPwd("web3_user").
				SetChecked(true).
				Save(ctx)
		} else {
			// 已登录用户直接绑定
			uu, err = tx.User.Get(ctx, userID)
		}
		if err != nil {
			tx.Rollback()
			return resp, err
		}

		// 不是已登录用户，则不需要创建 ea
		if userID == 0 {
			_, err = tx.ExternalAccount.Create().
				SetAppleUnique("").
				SetUserId(uu.ID).
				Save(ctx)
			if err != nil {
				tx.Rollback()
				return resp, err
			}
		}
		_, err = tx.Web3Address.
			Create().
			SetAddress(strings.ToLower(args.Payload.Address)).
			SetOwnerID(uu.ID).
			Save(ctx)
		if err != nil {
			tx.Rollback()
			return resp, err
		}
		err = tx.Commit()
		if err != nil {
			return resp, err
		}

		mu := &model.User{}
		mu.FromEnt(uu)
		resp.user = *mu
		resp.requestUserID = uu.ID
		return resp, nil
	}

	err = lcServcie.VerifySmsCode(*args.Phone, *args.Code)
	if err != nil {
		return
	}

	// 处理电话号码
	phone := *args.Phone
	if strings.HasPrefix(phone, "1") && len(phone) == 11 {
		phone = "86" + phone
	}
	phone = strings.TrimPrefix(phone, "+")
	u, err := model.EntClient.User.Query().Where(user.Phone(phone)).Only(ctx)

	if err != nil {
		return
	}

	_, err = model.
		EntClient.
		Web3Address.
		Create().
		SetAddress(strings.ToLower(args.Payload.Address)).
		SetOwner(u).
		Save(ctx)
	if err != nil {
		return
	}

	mu := &model.User{}
	mu.FromEnt(u)
	resp.user = *mu
	resp.requestUserID = u.ID
	return
}
