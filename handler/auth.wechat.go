package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	log "github.com/sirupsen/logrus"
)

type oauthWechatRequest struct {
	Code string `json:"code"`
}

type oauthWechatResponse struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	UnionID    string `json:"unionid"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

func (h *UserHandler) PostWechat() output {
	var reqData oauthWechatRequest

	if err := h.Ctx.ReadJSON(&reqData); err != nil {
		return NewJSONOutput(http.StatusBadRequest, err, nil)
	}

	resp, err := h.WechatService.Login(reqData.Code)

	if err != nil {
		return NewJSONOutput(http.StatusBadRequest, err, nil)
	}

	log.Println(resp.OpenID)

	external, err := h.WechatService.Load(resp.OpenID)
	// 404 web create account
	// 没有 external account, 需要创建一个
	if err != nil || external.ID == 0 {
		return NewJSONOutput(http.StatusNotFound, err, nil)
	}

	if external.WechatOpenID == "" {
		external.WechatOpenID = resp.OpenID
		buf, _ := json.Marshal(resp)
		external.WechatUser = buf
		if err := h.WechatService.Bind(external); err != nil {
			return NewJSONOutput(http.StatusInternalServerError, err, nil)
		}
	}

	user := &model.User{
		ID: external.UserID,
	}
	if err := h.Service.Get(user); err != nil {
		return NewJSONOutput(http.StatusInternalServerError, err, nil)
	}

	token, _ := utils.TokenGenerator(user.ID)
	log.Println(token, *user)
	return NewJSONOutput(http.StatusOK, nil, profileWithToken{
		Profile: *user,
		Token:   token,
	})

	return NewJSONOutput(http.StatusOK, nil, nil)
}

type wechatBindRequest struct {
	Email  string `json:"email"`
	Pwd    string `json:"password"`
	OpenID string `json:"openid"`
}

func (h *UserHandler) PostWechatBind() output {
	var bindReq wechatBindRequest
	if err := h.Ctx.ReadJSON(&bindReq); err != nil {
		return NewJSONOutput(http.StatusOK, nil, nil)
	}

	user := &model.User{
		Email: bindReq.Email,
		Pwd:   bindReq.Pwd,
	}

	if err := h.Service.Auth(user); err != nil {
		return NewJSONOutput(http.StatusForbidden, err, nil)
	}

	ea, err := h.WechatService.Load(bindReq.OpenID)

	if err != nil || ea.ID == 0 {
		return NewJSONOutput(http.StatusForbidden, errors.New("已经绑定过了哦~"), nil)
	}

	ea = model.ExternalAccount{
		UserID:       user.ID,
		WechatOpenID: bindReq.OpenID,
		WechatUser:   []byte("{}"),
	}

	if err := ea.CreateWechat(); err != nil {
		log.Error(err)
		return NewJSONOutput(http.StatusInternalServerError, err, nil)
	}

	token, _ := utils.TokenGenerator(user.ID)
	return NewJSONOutput(http.StatusOK, nil, profileWithToken{
		Profile: *user,
		Token:   token,
	})
}
