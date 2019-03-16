package model

import (
	"encoding/json"
	"io/ioutil"
	"net/http"
	"net/url"
	"time"

	"github.com/go-redis/redis"
)

type WechatService interface {
	getAccessToken() (string, error)
	Login(code string) (string, error)
}

type wechatService struct {
	cache     redis.Client
	accessKey string
}

type wechatAccessTokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	ErrCode     int    `json:"errcode"`
	ErrMsg      string `json:"errmsg"`
}

func NewWechatService(cache redis.Client) WechatService {
	return &wechatService{
		cache:     cache,
		accessKey: "wechat:accessToken",
	}
}

func (w *wechatService) getAccessToken() (string, error) {

	accessTokenInCache := w.cache.Get(w.accessKey).String()

	if accessTokenInCache != "" {
		return accessTokenInCache, nil
	}

	requestUrl, _ := url.Parse("https://api.weixin.qq.com/cgi-bin/token")
	requestParam := url.Values{}
	requestParam.Add("grant_type", "client_credential")
	// TODO: update appid, appsecret
	requestParam.Add("appid", "")
	requestParam.Add("appsecret", "")
	requestUrl.RawQuery = requestParam.Encode()

	res, err := http.Get(requestUrl.String())

	if err != nil {
		return "", err
	}

	defer res.Body.Close()

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		return "", err
	}

	var result wechatAccessTokenResponse
	exp := json.Unmarshal(body, &result)

	go w.cache.SetNX(w.accessKey, result.AccessToken, time.Minute*10)

	return result.AccessToken, exp
}

type loginResponse struct {
	Openid     string `json:"openid"`
	sessionKey string `json:"session_key"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

func (w *wechatService) Login(code string) (string, error) {
	requestUrl, _ := url.Parse("https://api.weixin.qq.com/sns/jscode")
	requestParam := url.Values{}
	requestParam.Add("js_code", code)
	requestParam.Add("grant_type", "authorization_code")
	// TODO: update appid, appsecret
	requestParam.Add("appid", "")
	requestParam.Add("appsecret", "")
	requestUrl.RawQuery = requestParam.Encode()

	res, err := http.Get(requestUrl.String())

	if err != nil {
		return "", err
	}

	defer res.Body.Close()

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		return "", err
	}

	var result loginResponse

	exp := json.Unmarshal(body, &result)

	return result.Openid, exp
}
