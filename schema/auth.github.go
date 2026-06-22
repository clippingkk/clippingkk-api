package schema

import (
	"context"
	"errors"

	"github.com/clippingkk/clippingkk-api/model"
	"github.com/google/go-github/v88/github"
	"golang.org/x/oauth2"
	"gorm.io/gorm"
)

func (QueryResolver) GithubAuth(ctx context.Context, args mpAuthArgs) (authResponse, error) {
	res := authResponse{}
	accessToken, err := model.GetGithubAccessToken(ctx, args.Code)

	if err != nil {
		return res, err
	}

	tc := oauth2.NewClient(ctx, oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: accessToken},
	))

	client, err := github.NewClient(github.WithHTTPClient(tc))
	if err != nil {
		return res, err
	}
	user, _, err := client.Users.Get(ctx, "")

	if err != nil {
		return res, err
	}

	email := user.GetEmail()

	if email == "" {
		return res, errors.New("email not found")
	}

	u := &model.User{
		Email: email,
	}

	if err := u.LoadByEmail(); err != nil || u.ID == 0 {
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return res, err
		}

		u.Name = user.GetName()
		u.Pwd = "github_loged"
		u.Avatar = user.GetAvatarURL()
		u.Checked = true

		if exp := u.Create(); exp != nil {
			return res, exp
		}
	}

	ea := &model.ExternalAccount{
		UserID: u.ID,
	}

	err = ea.LoadByUserID()
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return res, err
	}

	// 没有记录的错误，新建用户
	if err != nil {
		ea.GithubAccessToken = accessToken
		// ea.GithubUser = nil
		if exp := ea.Create(); exp != nil {
			return res, exp
		}
	} else {
		// 已经通过微信登陆过了，只是更新
		ea.GithubAccessToken = accessToken
		if exp := ea.UpdateGithub(); exp != nil {
			return res, exp
		}
	}

	res.user = *u
	return res, nil
}
