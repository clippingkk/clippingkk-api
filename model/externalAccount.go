package model

import (
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/jmoiron/sqlx/types"
)

type ExternalAccount struct {
	ID                int64          `json:"id" db:"id"`
	UserID            int64          `json:"user_id" db:"user_id"`
	WechatOpenID      string         `json:"wechat_openid" db:"wechat_openid"`
	WechatUnionID     string         `json:"wechat_unionid" db:"wechat_unionid"`
	GithubAccessToken string         `json:"github_access_token" db:"github_access_token"`
	GithubUser        types.JSONText `json:"-" db:"github_user"`
	WechatUser        types.JSONText `json:"-" db:"wechat_user"`
}

type GithubService interface {
	Load(accessToken string) (ExternalAccount, error)
	BindWhithinExternalAndUsers(userid int64, accessToken string) error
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

func (g *githubService) BindWhithinExternalAndUsers(userid int64, accessToken string) error {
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
