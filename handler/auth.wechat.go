package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/getsentry/raven-go"
	"github.com/jrallison/go-workers"
	"github.com/kataras/iris/v12/mvc"
	"github.com/sirupsen/logrus"
)

type oauthWechatRequest struct {
	Code string `json:"code" validate:"required,max=255,min=6"`
}

type oauthWechatResponse struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	UnionID    string `json:"unionid"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

// code 获取微信 openid
// 根据 openid 获取 有无 external_account
//     有 - users 表拿用户数据
//     无 - 创建 external_account
//          创建 users 一条记录
//          绑定 external_account 与 users 的关系
//
// 这里有个问题是已有 email 账户的用户在小程序中重新登陆是有两个账户的。需要在 bind 中删掉一个账户，并修复数据
func (h *UserHandler) PostWechatLogin() mvc.Response {
	var reqData oauthWechatRequest

	if err := h.Ctx.ReadJSON(&reqData); err != nil {
		return mvc.Response{
			Code:   http.StatusBadRequest,
			Object: NewJSONOutput(http.StatusNotFound, err, nil),
		}
	}

	if err := validate.Struct(reqData); err != nil {
		return mvc.Response{
			Code:   http.StatusBadRequest,
			Object: NewJSONOutput(http.StatusBadRequest, err, nil),
		}
	}

	resp, err := h.WechatService.Login(reqData.Code)

	if err != nil {
		logrus.Println(err)
		return mvc.Response{
			Code:   http.StatusBadRequest,
			Object: NewJSONOutput(http.StatusBadRequest, err, nil),
		}
	}

	logrus.Println("user openid: ", resp.OpenID)

	external, err := h.WechatService.Load(resp.OpenID)
	// 404 web create account
	// 没有 external account, 需要创建一个
	if err != nil && err == sql.ErrNoRows {
		external.WechatOpenID = resp.OpenID
		buf, _ := json.Marshal(resp)
		external.WechatUser = string(buf)
		if err := external.CreateWechat(); err != nil {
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
		user = &model.User{
			Name:      "NULL",
			Email:     "wechat.mp." + external.WechatOpenID + "@clippingkk.annatarhe.com",
			Pwd:       "not_allow_to_login",
			Avatar:    "null",
			CreatedAt: time.Now(),
			Checked:   true,
			UpdatedAt: time.Now(),
		}

		if err := h.Service.Create(user); err != nil {
			logrus.Println(err)
			return mvc.Response{
				Code:   http.StatusInternalServerError,
				Object: NewJSONOutput(http.StatusInternalServerError, err, nil),
			}
		}

		external.UserID = user.ID
		if err := h.WechatService.BindByOpenID(external); err != nil {
			return mvc.Response{
				Code:   http.StatusInternalServerError,
				Object: NewJSONOutput(http.StatusInternalServerError, err, nil),
			}
		}
	}

	token, _ := utils.TokenGenerator(user.ID)
	logrus.Println(token, *user)

	if user.WechatOpenid == "" {
		user.WechatOpenid = resp.OpenID
	}

	return mvc.Response{
		Code: http.StatusOK,
		Object: NewJSONOutput(http.StatusOK, nil, profileWithToken{
			Profile: *user,
			Token:   token,
		}),
	}
}

type wechatBindRequest struct {
	Email  string `json:"email" validate:"required,email,max=255,min=2"`
	Pwd    string `json:"password" validate:"required,max=255,min=6"`
	Openid string `json:"openid" validate:"required,max=255,min=6"`
}

// email + pwd 登陆
// openid 获取 external 账户
//                         由于微信登陆账户只读，所以不存在更新 clippings
// 更新 external_account 指向已有账户
// 删除旧的 user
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

	ea, err := h.WechatService.Load(bindReq.Openid)

	if err != nil {
		return mvc.Response{
			Code:   http.StatusNotFound,
			Object: NewJSONOutput(http.StatusNotFound, errors.New("不存在外部账户，请先小程序登陆哟~"), nil),
		}
	}

	if err := h.WechatService.BindExistUser(ea, user.ID); err != nil {
		return mvc.Response{
			Code:   http.StatusInternalServerError,
			Object: NewJSONOutput(http.StatusInternalServerError, err, nil),
		}
	}

	token, _ := utils.TokenGenerator(user.ID)

	// 审核绑定则会在一小时后取消
	if bindReq.Email == worker.AUDITING_EMAIL_FOR_WECHAT_MP {
		if _, err := workers.EnqueueAt(worker.CANCEL_WECHAT_BIND, "Add", time.Now().Add(time.Hour), bindReq.Email); err != nil {
			raven.CaptureErrorAndWait(err, nil)
		}
	}

	user.WechatOpenid = bindReq.Openid

	return mvc.Response{
		Code: http.StatusOK,
		Object: NewJSONOutput(http.StatusOK, nil, profileWithToken{
			Profile: *user,
			Token:   token,
		}),
	}
}
