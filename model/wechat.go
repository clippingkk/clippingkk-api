package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/ioutil"
	"net/http"
	"net/url"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type WechatService interface {
	getAccessToken() (string, error)
	Login(code string) (WechatLoginResponse, error)

	Load(openID string) (ExternalAccount, error)
	HasBind(openID string) bool
	BindByUserID(externalAccount ExternalAccount) error
	BindByOpenID(externalAccount ExternalAccount) error
	UnbindByEmail(email string) error

	// 绑定已有账户
	BindExistUser(account ExternalAccount, newUserID int) error

	GetQRCode(scene string, page string, isHyaline bool, width int) ([]byte, string, error)
}

type wechatService struct {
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

func NewWechatService() WechatService {
	return &wechatService{
		accessKey: "wechat:accessToken",
	}
}

func (w *wechatService) getAccessToken() (string, error) {

	accessTokenInCache, err := db.Redis.Get(w.accessKey).Result()

	if err == nil {
		return accessTokenInCache, nil
	}

	requestUrl, _ := url.Parse("https://api.weixin.qq.com/cgi-bin/token")
	requestParam := url.Values{}
	requestParam.Add("grant_type", "client_credential")
	requestParam.Add("appid", config.WECHAT_APPID)
	requestParam.Add("secret", config.WECHAT_SECRET)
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

	go db.Redis.SetNX(w.accessKey, result.AccessToken, time.Minute*10)

	return result.AccessToken, exp
}

func (w *wechatService) Login(code string) (WechatLoginResponse, error) {
	requestUrl, _ := url.Parse("https://api.weixin.qq.com/sns/jscode2session")
	requestParam := url.Values{}
	requestParam.Add("js_code", code)
	requestParam.Add("grant_type", "authorization_code")
	// TODO: update appid, appsecret
	requestParam.Add("appid", config.WECHAT_APPID)
	requestParam.Add("secret", config.WECHAT_SECRET)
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

	if result.ErrCode != 0 {
		return result, errors.New(result.ErrMsg)
	}

	return result, exp
}

func (w *wechatService) Load(openID string) (ExternalAccount, error) {
	var externalAccount ExternalAccount
	err := db.DB.Get(&externalAccount, "SELECT * from external_accounts WHERE wechat_openid = $1", openID)

	return externalAccount, err
}
func (w *wechatService) HasBind(openID string) bool {
	var has int
	err := db.DB.Get(&has, "SELECT 1 from external_accounts WHERE wechat_openid = $0", openID)
	if err != nil {
		logrus.Println(err)
		return false
	}

	return has == 1
}
func (w *wechatService) BindByUserID(externalAccount ExternalAccount) error {
	_, err := db.DB.Exec("UPDATE external_accounts SET wechat_openid = $1 WHERE user_id = $2", externalAccount.WechatOpenID, externalAccount.UserID)
	return err
}

func (w *wechatService) BindByOpenID(externalAccount ExternalAccount) error {
	_, err := db.DB.Exec("UPDATE external_accounts SET user_id = $1 WHERE wechat_openid = $2", externalAccount.UserID, externalAccount.WechatOpenID)
	return err
}

func (w *wechatService) BindExistUser(account ExternalAccount, newUserID int) error {
	tx, _ := db.DB.Begin()

	if _, err := tx.Exec("UPDATE external_accounts SET user_id = $1 WHERE wechat_openid = $2", newUserID, account.WechatOpenID); err != nil {
		tx.Rollback()
		return err
	}

	if _, err := tx.Exec("DELETE FROM users where id = $1", account.UserID); err != nil {
		tx.Rollback()
		return err
	}

	err := tx.Commit()
	if err != nil {
		return err
	}

	account.UserID = newUserID
	return nil
}

func (w *wechatService) UnbindByEmail(email string) error {
	user := User{
		Email: email,
	}
	if err := user.LoadByEmail(); err != nil {
		return err
	}

	if _, err := db.DB.Exec("DELETE FROM external_accounts WHERE user_id = $1", user.ID); err != nil {
		return err
	}

	return nil
}

type mpQRCodeRequest struct {
	Scene     string `json:"scene"`
	Page      string `json:"page"`
	IsHyaline bool   `json:"is_hyaline"`
	Wdith     int    `json:"width"`
}

func (w *wechatService) GetQRCode(scene string, page string, isHyaline bool, width int) ([]byte, string, error) {
	token, err := w.getAccessToken()
	if err != nil {
		return nil, "", err
	}

	requestURL, _ := url.Parse("https://api.weixin.qq.com/wxa/getwxacodeunlimit")
	requestParam := url.Values{}
	requestParam.Add("access_token", token)
	requestURL.RawQuery = requestParam.Encode()

	data := mpQRCodeRequest{
		Scene:     scene,
		Page:      page,
		IsHyaline: isHyaline,
		Wdith:     width,
	}

	requestBody, _ := json.Marshal(data)

	req, _ := http.NewRequest(http.MethodPost, requestURL.String(), bytes.NewBuffer(requestBody))
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{}
	resp, err := client.Do(req)

	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	f, err := ioutil.ReadAll(resp.Body)

	if err != nil {
		return nil, "", err
	}

	contentType := resp.Header.Get("Content-Type")

	return f, contentType, err
}

func BindWechatToUser(ea *ExternalAccount, newUser *User) error {
	return conn.Transaction(func(tx *gorm.DB) error {
		newID := newUser.ID

		oldUser := &User{
			ID: ea.UserID,
		}

		if err := tx.Delete(oldUser).Error; err != nil {
			return err
		}

		return tx.Model(ea).UpdateColumn("user_id", newID).Error
	})
}
