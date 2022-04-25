package schema

import (
	"context"
	"errors"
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
	isValid := web3Service.VerifySignature(args.Payload.Address, args.Payload.Text, args.Payload.Signature)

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
					args.Payload.Address,
				),
			),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		resp.isNewUserFromWeb3 = true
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
	Phone   string
	Code    string
	Payload web3VerifyPayloadArgs
}

func (QueryResolver) BindWeb3Address(ctx context.Context, args bindWeb3AddressArgs) (resp authResponse, err error) {
	err = lcServcie.VerifySmsCode(args.Phone, args.Code)
	if err != nil {
		return
	}

	isValid := web3Service.VerifySignature(args.Payload.Address, args.Payload.Text, args.Payload.Signature)

	if !isValid {
		err = errors.New("signature invalid")
		return
	}

	exist, err := model.
		EntClient.
		User.
		Query().
		Where(
			user.HasAddressWith(
				web3address.Address(
					args.Payload.Address,
				),
			),
		).
		Exist(ctx)

	if err != nil {
		return
	}

	// 已存在，不能绑定
	if exist {
		err = errors.New("the address already binded")
		return
	}

	// 处理电话号码
	phone := args.Phone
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
		SetAddress(args.Payload.Address).
		SetOwner(u).
		Save(ctx)
	if err != nil {
		return
	}

	resp.isNewUserFromWeb3 = false
	mu := &model.User{}
	mu.FromEnt(u)
	resp.user = *mu
	resp.requestUserID = u.ID
	return
}
