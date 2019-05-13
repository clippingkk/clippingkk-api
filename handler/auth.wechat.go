package handler

import (
	"log"
	"net/http"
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

const CODE_2_SESSION = "https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code"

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

	// todo
	return NewJSONOutput(http.StatusOK, nil, nil)
}
