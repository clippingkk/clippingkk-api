package model

import (
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/jmoiron/sqlx/types"
)

type ExternalAccount struct {
	ID                int            `json:"id" gorm:"column:id" db:"id"`
	UserID            int            `json:"user_id" gorm:"column:user_id" db:"user_id"`
	WechatOpenID      string         `json:"wechat_openid" gorm:"column:wechat_openid" db:"wechat_openid"`
	WechatUnionID     string         `json:"wechat_unionid" gorm:"column:wechat_unionid" db:"wechat_unionid"`
	GithubAccessToken string         `json:"github_access_token" gorm:"column:github_access_token" db:"github_access_token"`
	GithubUser        types.JSONText `json:"-" gorm:"type:json;column:github_user;default:'{}'" db:"github_user"`
	AppleUnique       string         `json:"appleUnique" gorm:"column:apple_unique"`
	WechatUser        types.JSONText `json:"-" gorm:"type:json;column:wechat_user;default:'{}'" db:"wechat_user"`
}

type GithubService interface {
	Load(accessToken string) (ExternalAccount, error)
	BindWhithinExternalAndUsers(userid int, accessToken string) error
}

type githubService struct {
}

func NewGithubService() GithubService {
	return &githubService{}
}

func (g *githubService) Load(accessToken string) (ExternalAccount, error) {
	var externalAccount ExternalAccount
	err := db.DB.Get(&externalAccount, "SELECT * from external_accounts WHERE github_access_token = $1", accessToken)

	return externalAccount, err
}

func (g *githubService) BindWhithinExternalAndUsers(userid int, accessToken string) error {
	_, err := db.DB.Exec("UPDATE external_accounts SET github_access_token = $1 WHERE user_id = $2", accessToken, userid)
	return err
}

func (externalAcc *ExternalAccount) Create() error {
	_, err := db.DB.NamedExec("INSERT INTO external_accounts(user_id, github_access_token, github_user) VALUES(:user_id, :github_access_token, :github_user)", externalAcc)
	return err
}

func (externalAcc *ExternalAccount) CreateWechat() error {
	_, err := db.DB.NamedExec("INSERT INTO external_accounts(user_id, wechat_openid, wechat_user) VALUES(:user_id, :wechat_openid, :wechat_user)", externalAcc)
	return err
}

func (externalAcc *ExternalAccount) LoadByOpenID() error {
	return conn.Where("wechat_openid = ?", externalAcc.WechatOpenID).First(externalAcc).Error
}

func (ea *ExternalAccount) LoadByGithubAccessToken() error {
	return conn.
		Where("github_access_token = ?", ea.GithubAccessToken).
		First(ea).
		Error
}

func (ea *ExternalAccount) LoadByAppleUnique() error {
	return conn.
		Where("apple_unique = ?", ea.AppleUnique).
		First(ea).
		Error
}

func (ea *ExternalAccount) UpdateGithub() error {
	return conn.
		Model(ea).
		Where("id = ?", ea.ID).
		UpdateColumn("github_access_token", ea.GithubAccessToken).
		Error
}

func (externalAcc *ExternalAccount) LoadByUserID() error {
	return conn.Where("user_id = ?", externalAcc.UserID).Find(externalAcc).Error
}

func (a *ExternalAccount) BindUserID(userID int) error {
	return conn.
		Model(a).
		Where("wechat_openid = ?", a.WechatOpenID).
		Update("user_id", userID).
		Error
}
func (a *ExternalAccount) BindAppleUnique(userID int) error {
	return conn.
		Model(a).
		Where("apple_unique = ?", a.AppleUnique).
		Update("user_id", userID).
		Error
}

func (a *ExternalAccount) Delete() error {
	return conn.Model(a).Where("id = ?", a.ID).Delete(a).Error
}
