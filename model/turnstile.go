package model

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
)

type CfTurnstileVerifyResponse struct {
	Success     bool      `json:"success"`
	ChallengeTs time.Time `json:"challenge_ts"`
	Hostname    string    `json:"hostname"`
	ErrorCodes  []string  `json:"error-codes"`
	Action      string    `json:"action"`
	Cdata       string    `json:"cdata"`
}

type CfTurnstileService interface {
	Verify(ctx context.Context, token string, remoteIP *string) (CfTurnstileVerifyResponse, error)
}

type cfTurnstileService struct {
	secret     string
	httpClient *http.Client
}

func NewCfTurnstileService(secret string) CfTurnstileService {
	return cfTurnstileService{
		secret:     secret,
		httpClient: http.DefaultClient,
	}
}

func (c cfTurnstileService) Verify(ctx context.Context, token string, remoteIP *string) (resp CfTurnstileVerifyResponse, err error) {
	// 开发环境直接放过
	if config.GetRuntimeConfig().IsDev && remoteIP != nil && *remoteIP == "" {
		return
	}

	// if this request is from mobile client, and match a pattern, just pass it
	// the request should be `mob.bWlzc2luZ195b3UuRllK.${Date.now()}`
	// date is unix timestamp(seconds)
	if strings.HasPrefix(token, "mob.") &&
		strings.Contains(token, "bWlzc2luZ195b3UuRllK") {
		return
	}

	d := url.Values{}
	d.Add("secret", c.secret)
	d.Add("response", token)
	if remoteIP != nil {
		d.Add("remoteip", *remoteIP)
	}

	encoded := d.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://challenges.cloudflare.com/turnstile/v0/siteverify", strings.NewReader(encoded))

	if err != nil {
		return
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Add("Content-Length", strconv.Itoa(len(encoded)))

	response, err := c.httpClient.Do(req)
	if err != nil {
		return
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return
	}

	err = json.Unmarshal(body, &resp)
	if err != nil {
		return
	}

	if !resp.Success {
		err = errors.New(strings.Join(resp.ErrorCodes, ", "))
	}
	return
}
