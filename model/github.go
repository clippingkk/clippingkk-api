package model

import (
	"encoding/json"
	"errors"
	"io/ioutil"
	"net/http"
	"net/url"

	"github.com/clippingkk/clippingkk-api/config"
)

type githubAccessRequestBody struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	Code         string `json:"code"`
}

type githubAccessResponseBody struct {
	TokenType   string `json:"token_type"`
	AccessToken string `json:"access_token"`
}

func GetGithubAccessToken(code string) (githubRespJson githubAccessResponseBody, err error) {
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
