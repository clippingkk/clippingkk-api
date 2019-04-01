package model

import (
	"git.annatarhe.com/kindle-viewer/clippingkk-api/db"
)

type ExternalAccount struct {
	ID                int64  `json:"id"`
	UserID            int64  `json:"user_id"`
	WechatOpenID      string `json:"wechat_openid"`
	WechatUnionID     string `json:"wechat_unionid"`
	GithubAccessToken string `json:"github_access_token"`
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
	err := db.DB.Get(&externalAccount, "SELECT * from external_accounts WHERE github_access_token = %1", accessToken)

	return externalAccount, err
}

func (g *githubService) BindWhithinExternalAndUsers(userid int64, accessToken string) error {
	_, err := db.DB.Exec("UPDATE external_accounts SET github_access_token = $1 WHERE user_id = $2", accessToken, userid)
	return err
}
