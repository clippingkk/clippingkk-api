package handler

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"time"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/config"
	"git.annatarhe.com/kindle-viewer/clippingkk-api/model"
	"git.annatarhe.com/kindle-viewer/clippingkk-api/utils"
)

type oauthGithubCodeReq struct {
	Code string `json:"code"`
}

type githubAccessRequestBody struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	Code         string `json:"code"`
}

type githubAccessResponseBody struct {
	TokenType   string `json:"token_type"`
	AccessToken string `json:"access_token"`
}

func getGithubAccessToken(code string) (githubRespJson githubAccessResponseBody, err error) {
	authReqBody, err := json.Marshal(githubAccessRequestBody{
		ClientID:     config.GithubClientID,
		ClientSecret: config.GithubClientSecret,
		Code:         code,
	})

	if err != nil {
		return
	}

	req, err := http.NewRequest(http.MethodPost, "https://github.com/login/oauth/access_token", bytes.NewBuffer(authReqBody))

	if err != nil {
		return
	}

	req.Header.Add("Accept", "application/json")
	client := &http.Client{}
	resp, err := client.Do(req)

	if err != nil {
		return
	}
	defer resp.Body.Close()

	githubResp, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return
	}

	err = json.Unmarshal(githubResp, &githubRespJson)
	return
}

type githubUserProfile struct {
	Login             string    `json:"login"`
	ID                int64     `json:"id"`
	AvatarURL         string    `json:"avatar_url"`
	GravatarID        string    `json:"gravatar_id"`
	URL               string    `json:"url"`
	HtmlURL           string    `json:"html_url"`
	FollowersURL      string    `json:"followers_url"`
	FollowingURL      string    `json:"following_url"`
	GistURL           string    `json:"gist_url"`
	StarredURL        string    `json:"starred_url"`
	SubscriptionsURL  string    `json:"subscriptions_url"`
	OrganizationsURL  string    `json:"organizations_url"`
	ReposURL          string    `json:"repos_url"`
	EventsURL         string    `json:"events_url"`
	ReceivedEventsURL string    `json:"received_events_url"`
	Type              string    `json:"type"`
	SiteAdmin         string    `json:"site_admin"`
	Name              string    `json:"name"`
	Company           string    `json:"company"`
	Blog              string    `json:"blog"`
	Location          string    `json:"location"`
	Email             string    `json:"email"`
	Hireable          string    `json:"hireable"`
	Bio               string    `json:"bio"`
	PublicRepos       string    `json:"public_repos"`
	PublicGists       string    `json:"public_gists"`
	Followers         string    `json:"followers"`
	Following         string    `json:"following"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func getGithubUserProfile(accessToken string) (githubUser githubUserProfile, err error) {
	url := fmt.Sprintf("https://api.github.com/user?access_token=%s", accessToken)
	resp, err := http.Get(url)
	if err != nil {
		return
	}

	defer resp.Body.Close()

	respBuf, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return
	}

	err = json.Unmarshal(respBuf, &githubUser)
	return
}

func (h *UserHandler) GetGithub() output {
	var reqData oauthGithubCodeReq

	if err := h.Ctx.ReadJSON(&reqData); err != nil {
		return NewJSONOutput(http.StatusBadRequest, err, nil)
	}

	githubRespJson, err := getGithubAccessToken(reqData.Code)

	if err != nil {
		return NewJSONOutput(http.StatusInternalServerError, err, nil)
	}

	// 这里拿到了 github access token
	externalAccount, accountErr := h.GithubService.Load(githubRespJson.AccessToken)

	// 有外部账户，正常获取用户，生成 token，返回出去
	if accountErr == nil {
		user := &model.User{
			ID: externalAccount.UserID,
		}
		if exp := h.Service.Get(user); exp != nil {
			return NewJSONOutput(http.StatusInternalServerError, err, nil)
		}
		token, _ := utils.TokenGenerator(user.ID)
		log.Println(token, user.ID)
		return NewJSONOutput(http.StatusOK, nil, profileWithToken{
			Profile: *user,
			Token:   token,
		})
	}

	// 没有账户，而且是未知错误
	if accountErr != nil && accountErr != sql.ErrNoRows {
		return NewJSONOutput(http.StatusInternalServerError, err, nil)
	}

	// 没有外部账户，需要检查是不是未绑定状态
	githubUser, err := getGithubUserProfile(githubRespJson.AccessToken)
	if err != nil {
		return NewJSONOutput(http.StatusInternalServerError, err, nil)
	}

	if githubUser.Email == "" {
		return NewJSONOutput(http.StatusBadRequest, errors.New("github 未绑定邮箱，请先绑定 github 邮箱或使用邮箱注册账户"), nil)
	}

	user, err := h.Service.LoadByEmail(githubUser.Email)

	// 已有账户，绑定
	if err == nil {
		if exp := h.GithubService.BindWhithinExternalAndUsers(user.ID, githubRespJson.AccessToken); exp != nil {
			return NewJSONOutput(http.StatusInternalServerError, err, nil)
		}
		token, _ := utils.TokenGenerator(user.ID)

		return NewJSONOutput(http.StatusOK, nil, profileWithToken{
			Profile: *user,
			Token:   token,
		})
	}

	u := &model.User{
		Email:   githubUser.Email,
		Name:    githubUser.Login,
		Pwd:     utils.RandStringRunes(16),
		Avatar:  githubUser.AvatarURL,
		Checked: true,
	}

	if err := h.Service.CreateUser(u); err != nil {
		return NewJSONOutput(http.StatusInternalServerError, err, nil)
	}

	createdUser, _ := h.Service.LoadByEmail(githubUser.Email)

	if err := h.GithubService.BindWhithinExternalAndUsers(createdUser.ID, githubRespJson.AccessToken); err != nil {
		return NewJSONOutput(http.StatusInternalServerError, err, nil)
	}

	token, _ := utils.TokenGenerator(createdUser.ID)

	return NewJSONOutput(http.StatusOK, nil, profileWithToken{
		Profile: *createdUser,
		Token:   token,
	})
}
