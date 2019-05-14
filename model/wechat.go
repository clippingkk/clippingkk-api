package model

import (
	"encoding/json"
	"io/ioutil"
	"net/http"
	"net/url"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/go-redis/redis"
	log "github.com/sirupsen/logrus"
)

type WechatService interface {
	getAccessToken() (string, error)
	Login(code string) (WechatLoginResponse, error)

	Load(openID string) (ExternalAccount, error)
	HasBind(openID string) bool
	Bind(externalAccount ExternalAccount) error
}

type wechatService struct {
	cache     *redis.Client
	accessKey string
}

type wechatAccessTokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	ErrCode     int    `json:"errcode"`
	ErrMsg      string `json:"errmsg"`
}

type WechatLoginResponse struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	UnionID    string `json:"unionid"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

func NewWechatService(cache *redis.Client) WechatService {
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
	requestParam.Add("appid", config.WECHAT_APPID)
	requestParam.Add("appsecret", config.WECHAT_SECRET)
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

func (w *wechatService) Login(code string) (WechatLoginResponse, error) {
	requestUrl, _ := url.Parse("https://api.weixin.qq.com/sns/jscode2session")
	requestParam := url.Values{}
	requestParam.Add("js_code", code)
	requestParam.Add("grant_type", "authorization_code")
	// TODO: update appid, appsecret
	requestParam.Add("appid", config.WECHAT_APPID)
	requestParam.Add("appsecret", config.WECHAT_SECRET)
	requestUrl.RawQuery = requestParam.Encode()

	res, err := http.Get(requestUrl.String())
	var result WechatLoginResponse

	if err != nil {
		return result, err
	}

	defer res.Body.Close()

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		return result, err
	}

	exp := json.Unmarshal(body, &result)

	return result, exp
}

func (w *wechatService) Load(openID string) (ExternalAccount, error) {
	var externalAccount ExternalAccount
	err := db.DB.Get(&externalAccount, "SELECT * from external_accounts WHERE wechat_openid = $0", openID)

	return externalAccount, err
}
func (w *wechatService) HasBind(openID string) bool {
	var has int
	err := db.DB.Get(&has, "SELECT 1 from external_accounts WHERE wechat_openid = $0", openID)
	if err != nil {
		log.Println(err)
		return false
	}

	return has == 1
}
func (w *wechatService) Bind(externalAccount ExternalAccount) error {
	_, err := db.DB.Exec("UPDATE external_accounts SET wechat_openid = $1 WHERE user_id = $2", externalAccount.WechatOpenID, externalAccount.UserID)
	return err
}
