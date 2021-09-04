package model

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/medivhzhan/weapp/v3"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type WechatService interface {
	Login(code string) (db.WechatLoginResponse, error)

	Load(openID string) (ExternalAccount, error)
	HasBind(openID string) bool
	BindByUserID(externalAccount ExternalAccount) error
	BindByOpenID(externalAccount ExternalAccount) error
	UnbindByEmail(email string) error
	MsgCheck(msg string) (bool, error)

	GetQRCode(scene string, page string, isHyaline bool, width int, color weapp.Color) ([]byte, string, error)
}

type wechatService struct {
	accessKey string
	client    *weapp.Client
}

type wechatAccessTokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	ErrCode     int    `json:"errcode"`
	ErrMsg      string `json:"errmsg"`
}

func NewWechatService() WechatService {
	client := weapp.NewClient(config.WECHAT_APPID, config.WECHAT_SECRET)
	return &wechatService{
		accessKey: "wechat:accessToken",
		client:    client,
	}
}

func (w *wechatService) getAccessToken() (string, error) {
	accessTokenInCache, err := db.Redis.Get(context.Background(), w.accessKey).Result()
	if err == nil {
		return accessTokenInCache, nil
	}

	resp, err := w.client.GetAccessToken()
	if err != nil {
		return "", err
	}
	go db.Redis.SetNX(context.Background(), w.accessKey, resp.AccessToken, time.Minute*90)
	return resp.AccessToken, nil
}
func (w *wechatService) MsgCheck(msg string) (bool, error) {
	resp, err := w.client.MSGSecCheck(msg)
	if err != nil {
		return false, err
	}

	return resp.ErrCode == 0, nil
}

func (w *wechatService) Login(code string) (db.WechatLoginResponse, error) {
	resp, err := w.client.Login(code)
	result := db.WechatLoginResponse{}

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

func (w *wechatService) GetQRCode(scene string, page string, isHyaline bool, width int, color weapp.Color) ([]byte, string, error) {
	payload := &weapp.UnlimitedQRCode{
		Scene:     scene,
		Page:      page,
		IsHyaline: isHyaline,
		Width:     width,
		LineColor: color,
	}

	resp, res, err := w.client.GetUnlimitedQRCode(payload)
	if err != nil {
		// 处理一般错误信息
		return nil, "", err
	}

	if err := res.GetResponseError(); err != nil {
		// 处理微信返回错误信息
		return nil, "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode > http.StatusNoContent {
		return nil, "", errors.New(resp.Status)
	}

	f, err := io.ReadAll(resp.Body)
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

		logrus.Println("ea", oldUser, ea.ID, ea.UserID)

		err := tx.
			Where("email LIKE ?", "wechat.mp.%@clippingkk.annatarhe.com").
			Where("id = ?", ea.UserID).
			Delete(oldUser).
			Error
		if err != nil {
			return err
		}

		return tx.
			Model(ea).
			UpdateColumn("user_id", newID).
			Where("id = ?", ea.ID).
			Error
	})
}
