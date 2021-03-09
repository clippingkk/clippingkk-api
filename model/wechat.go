package model

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/medivhzhan/weapp/v2"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type WechatService interface {
	Login(code string) (WechatLoginResponse, error)

	Load(openID string) (ExternalAccount, error)
	HasBind(openID string) bool
	BindByUserID(externalAccount ExternalAccount) error
	BindByOpenID(externalAccount ExternalAccount) error
	UnbindByEmail(email string) error
	MsgCheck(msg string) (bool, error)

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
	accessTokenInCache, err := db.Redis.Get(context.Background(), w.accessKey).Result()
	if err == nil {
		return accessTokenInCache, nil
	}

	resp, err := weapp.GetAccessToken(config.WECHAT_APPID, config.WECHAT_SECRET)
	if err != nil {
		return "", err
	}
	go db.Redis.SetNX(context.Background(), w.accessKey, resp.AccessToken, time.Minute*90)
	return resp.AccessToken, nil
}
func (w *wechatService) MsgCheck(msg string) (bool, error) {
	token, err := w.getAccessToken()
	if err != nil {
		return false, err
	}

	resp, err := weapp.MSGSecCheck(token, msg)
	if err != nil {
		return false, err
	}

	return resp.ErrCode == 0, nil
}

func (w *wechatService) Login(code string) (WechatLoginResponse, error) {
	resp, err := weapp.Login(config.WECHAT_APPID, config.WECHAT_SECRET, code)

	result := WechatLoginResponse{}

	if err != nil {
		return result, err
	}

	if resp.ErrCode != 0 {
		return result, errors.New(result.ErrMsg)
	}

	result.OpenID = resp.OpenID
	result.UnionID = resp.UnionID
	result.SessionKey = resp.SessionKey
	result.ErrCode = resp.ErrCode
	result.ErrMsg = resp.ErrMSG

	return result, nil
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

	if resp.StatusCode > http.StatusNoContent {
		return nil, "", errors.New(resp.Status)
	}

	f, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	contentType := resp.Header.Get("Content-Type")
	return f, contentType, err
}

func BindWechatToUser(ea *ExternalAccount, newUser *User) error {
	return conn.Transaction(func(tx *gorm.DB) error {
		newID := newUser.ID

		oldUser := &User{
			ID: ea.UserID,
		}

		logrus.Println("ea", oldUser, ea.ID, ea.UserID)

		if err := tx.Delete(oldUser).Error; err != nil {
			return err
		}

		return tx.Model(ea).UpdateColumn("user_id", newID).Where("id = ?", ea.ID).Error
	})
}
