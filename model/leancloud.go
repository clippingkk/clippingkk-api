package model

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const (
	LeancloudHost = "https://clippingkk-lc.annatarhe.cn"
)

type LeancloudService interface {
	VerifySmsCode(phone, code, token string) error
}

type leancloudService struct {
	host       string
	apiVersion string
	appID      string
	appKey     string
}

func NewLeancloudService(host, apiVersion, appID, appKey string) LeancloudService {
	return leancloudService{
		host:       host,
		apiVersion: apiVersion,
		appID:      appID,
		appKey:     appKey,
	}
}

type leancloudError struct {
	Code  int    `json:"code"`
	Error string `json:"error"`
}

func (l leancloudService) newRequest(p string, body io.Reader) (*http.Request, error) {

	requestURL := fmt.Sprintf("%s/%s/%s", l.host, l.apiVersion, p)

	req, err := http.NewRequest(http.MethodPost, requestURL, body)

	if err != nil {
		return nil, err
	}

	req.Header.Add("X-LC-Id", l.appID)
	req.Header.Add("X-LC-Key", l.appKey)
	req.Header.Add("Content-Type", "application/json")
	return req, nil
}

func (l leancloudService) do(req *http.Request, bind interface{}) error {
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	responseBuf, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode >= 400 {
		var result leancloudError
		if err := json.Unmarshal(responseBuf, &result); err != nil {
			return err
		}
		return fmt.Errorf("%d: %s", result.Code, result.Error)
	}

	if bind != nil {
		if err := json.Unmarshal(responseBuf, bind); err != nil {
			return err
		}
	}
	return nil
}

func (l leancloudService) VerifySmsCode(phone, code, token string) error {
	payload := map[string]string{
		"mobilePhoneNumber": phone,
		"verify_token":      token,
	}
	payloadBuf, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := l.newRequest("verifySmsCode/"+code, bytes.NewBuffer(payloadBuf))
	if err != nil {
		return err
	}
	return l.do(req, nil)
}
