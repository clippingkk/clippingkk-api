package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/sirupsen/logrus"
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
	requestUrl, _ := url.Parse("https://github.com/login/oauth/access_token")
	requestParam := url.Values{}
	requestParam.Add("client_id", config.GithubClientID)
	requestParam.Add("client_secret", config.GithubClientSecret)
	requestParam.Add("code", code)
	requestUrl.RawQuery = requestParam.Encode()

	req, err := http.NewRequest(http.MethodPost, requestUrl.String(), nil)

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

	if githubRespJson.AccessToken == "" {
		err = errors.New("code has error")
	}

	return
}

type githubUserProfile struct {
	Login             string    `json:"login"`
	ID                int       `json:"id"`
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
	SiteAdmin         bool      `json:"site_admin"`
	Name              string    `json:"name"`
	Company           string    `json:"company"`
	Blog              string    `json:"blog"`
	Location          string    `json:"location"`
	Email             string    `json:"email"`
	Hireable          bool      `json:"hireable"`
	Bio               string    `json:"bio"`
	PublicRepos       int       `json:"public_repos"`
	PublicGists       int       `json:"public_gists"`
	Followers         int       `json:"followers"`
	Following         int       `json:"following"`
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

	logrus.Info("status code", resp.StatusCode)
	if resp.StatusCode != http.StatusOK {
		err = fmt.Errorf("fetch github user status code with: %d", resp.StatusCode)
		return
	}

	respBuf, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return
	}

	err = json.Unmarshal(respBuf, &githubUser)
	return
}

func (h *UserHandler) PostGithub() output {
	var reqData oauthGithubCodeReq

	if err := h.Ctx.ReadJSON(&reqData); err != nil {
		return NewJSONOutput(http.StatusBadRequest, err, nil)
	}

	githubRespJson, err := getGithubAccessToken(reqData.Code)

	logrus.Info("github user error", err)

	if err != nil {
		logrus.Error(err)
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
			logrus.Error(err)
			return NewJSONOutput(http.StatusInternalServerError, err, nil)
		}

		token, _ := utils.TokenGenerator(user.ID)
		return NewJSONOutput(http.StatusOK, nil, profileWithToken{
			Profile: *user,
			Token:   token,
		})
	}

	logrus.Info("account error", accountErr)
	// 没有外币账户，而且是未知错误
	if accountErr != nil && accountErr != sql.ErrNoRows {
		logrus.Error(accountErr)
		return NewJSONOutput(http.StatusInternalServerError, accountErr, nil)
	}

	// 没有外部账户，需要检查是不是未绑定状态
	githubUser, err := getGithubUserProfile(githubRespJson.AccessToken)
	if err != nil {
		logrus.Error(err)
		return NewJSONOutput(http.StatusInternalServerError, err, nil)
	}

	if githubUser.Email == "" {
		return NewJSONOutput(http.StatusBadRequest, errors.New("github 未绑定邮箱，请先绑定 github 邮箱或使用邮箱注册账户"), nil)
	}

	user, err := h.Service.LoadByEmail(githubUser.Email)

	// 有外部账户，有个人账户，单纯绑定即可
	if err != nil && accountErr == sql.ErrNoRows {
		if err := h.GithubService.BindWhithinExternalAndUsers(user.ID, githubRespJson.AccessToken); err != nil {
			logrus.Error(err)
			return NewJSONOutput(http.StatusInternalServerError, err, nil)
		}

		token, _ := utils.TokenGenerator(user.ID)

		return NewJSONOutput(http.StatusOK, nil, profileWithToken{
			Profile: user,
			Token:   token,
		})
	}

	// 没有外部账户，没有个人账户
	if err == sql.ErrNoRows {
		// 创建个人账户
		u := &model.User{
			Email:   githubUser.Email,
			Name:    githubUser.Login,
			Pwd:     utils.RandStringRunes(16),
			Avatar:  githubUser.AvatarURL,
			Checked: true,
		}

		if err := h.Service.CreateUser(u); err != nil {
			logrus.Error(err)
			return NewJSONOutput(http.StatusInternalServerError, err, nil)
		}

		user, err = h.Service.LoadByEmail(githubUser.Email)

		if err != nil {
			logrus.Error(err)
			return NewJSONOutput(http.StatusInternalServerError, err, nil)
		}
	}

	// 没有帐户，外部账户信息
	githubUserBuf, _ := json.Marshal(githubUser)

	ea := &model.ExternalAccount{
		UserID:            user.ID,
		GithubAccessToken: githubRespJson.AccessToken,
		GithubUser:        string(githubUserBuf),
	}

	if err := ea.Create(); err != nil {
		logrus.Error(err)
		return NewJSONOutput(http.StatusInternalServerError, err, nil)
	}

	token, _ := utils.TokenGenerator(user.ID)

	return NewJSONOutput(http.StatusOK, nil, profileWithToken{
		Profile: user,
		Token:   token,
	})
}
