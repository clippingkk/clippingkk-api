package model

import (
	"github.com/clippingkk/clippingkk-api/db"
)

type ExternalAccount struct {
	ID                int    `json:"id" gorm:"column:id"`
	UserID            int    `json:"user_id" gorm:"column:user_id"`
	WechatOpenID      string `json:"wechat_openid" gorm:"column:wechat_openid"`
	WechatUnionID     string `json:"wechat_unionid" gorm:"column:wechat_unionid"`
	GithubAccessToken string `json:"github_access_token" gorm:"column:github_access_token"`
	GithubUser        string `json:"-" gorm:"column:github_user"`
	WechatUser        string `json:"-" gorm:"column:wechat_user"`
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

func (externalAcc *ExternalAccount) LoadByUserID() error {
	return conn.Where("user_id = ?", externalAcc.UserID).Find(externalAcc).Error
}
