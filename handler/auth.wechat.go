package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/kataras/iris/mvc"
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

func (h *UserHandler) PostWechat() mvc.Response {
	var reqData oauthWechatRequest

	if err := h.Ctx.ReadJSON(&reqData); err != nil {
		return mvc.Response{
			Code:   http.StatusBadRequest,
			Object: NewJSONOutput(http.StatusNotFound, err, nil),
		}
	}

	resp, err := h.WechatService.Login(reqData.Code)

	if err != nil {
		return mvc.Response{
			Code:   http.StatusBadRequest,
			Object: NewJSONOutput(http.StatusNotFound, err, nil),
		}
	}

	log.Println(resp.OpenID)

	external, err := h.WechatService.Load(resp.OpenID)
	// 404 web create account
	// 没有 external account, 需要创建一个
	if err != nil || external.ID == 0 {
		return mvc.Response{
			Code:   http.StatusNotFound,
			Object: NewJSONOutput(http.StatusNotFound, err, nil),
		}
	}

	if external.WechatOpenID == "" {
		external.WechatOpenID = resp.OpenID
		buf, _ := json.Marshal(resp)
		external.WechatUser = buf
		if err := h.WechatService.Bind(external); err != nil {
			return mvc.Response{
				Code:   http.StatusInternalServerError,
				Object: NewJSONOutput(http.StatusNotFound, err, nil),
			}
		}
	}

	user := &model.User{
		ID: external.UserID,
	}
	if err := h.Service.Get(user); err != nil {
		return mvc.Response{
			Code:   http.StatusNotFound,
			Object: NewJSONOutput(http.StatusNotFound, err, nil),
		}
	}

	token, _ := utils.TokenGenerator(user.ID)
	log.Println(token, *user)
	return mvc.Response{
		Code: http.StatusOK,
		Object: NewJSONOutput(http.StatusOK, nil, profileWithToken{
			Profile: *user,
			Token:   token,
		}),
	}
}

type wechatBindRequest struct {
	Email     string `json:"email" validate:"required,email,max=255,min=2"`
	Pwd       string `json:"password" validate:"required,max=255,min=6"`
	LoginCode string `json:"code" validate:"required,max=255,min=6"`
}

func (h *UserHandler) PostWechatBind() mvc.Response {
	var bindReq wechatBindRequest
	if err := h.Ctx.ReadJSON(&bindReq); err != nil {
		return mvc.Response{
			Code:   http.StatusBadRequest,
			Object: NewJSONOutput(http.StatusBadRequest, err, nil),
		}
	}

	if err := validate.Struct(bindReq); err != nil {
		return mvc.Response{
			Code:   http.StatusBadRequest,
			Object: NewJSONOutput(http.StatusBadRequest, err, nil),
		}
	}

	user := &model.User{
		Email: bindReq.Email,
		Pwd:   bindReq.Pwd,
	}

	if err := h.Service.Auth(user); err != nil {
		return mvc.Response{
			Code:   http.StatusForbidden,
			Object: NewJSONOutput(http.StatusForbidden, err, nil),
		}
	}

	loginRes, err := h.WechatService.Login(bindReq.LoginCode)
	if err != nil {
		return mvc.Response{
			Code:   http.StatusBadGateway,
			Object: NewJSONOutput(http.StatusBadRequest, err, nil),
		}
	}
	ea, err := h.WechatService.Load(loginRes.OpenID)

	if err != nil || ea.ID == 0 {
		return mvc.Response{
			Code:   http.StatusForbidden,
			Object: NewJSONOutput(http.StatusForbidden, errors.New("已经绑定过了哦~"), nil),
		}
	}

	ea = model.ExternalAccount{
		UserID:       user.ID,
		WechatOpenID: loginRes.OpenID,
		WechatUser:   []byte("{}"),
	}

	if err := ea.CreateWechat(); err != nil {
		log.Error(err)
		return mvc.Response{
			Code:   http.StatusInternalServerError,
			Object: NewJSONOutput(http.StatusInternalServerError, err, nil),
		}
	}

	token, _ := utils.TokenGenerator(user.ID)
	return mvc.Response{
		Code: http.StatusOK,
		Object: NewJSONOutput(http.StatusOK, nil, profileWithToken{
			Profile: *user,
			Token:   token,
		}),
	}
}
