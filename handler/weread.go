package handler

import (
	"bytes"
	"encoding/json"
	"io/ioutil"
	"net/http"
	"net/http/httputil"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type wereadLoginResponse struct {
	UID string `json:"uid" binding:"required"`
}

func WereadLogin(c *gin.Context) {
	var res wereadLoginResponse
	_, err := doWeReadRequest("https://weread.qq.com/web/login/getuid", nil, &res)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, res)
}

type wereadLoginInfoResponse struct {
	Skey        string `json:"skey"`
	Vid         int    `json:"vid"`
	RedirectURI string `json:"redirect_uri"`
	Pf          int    `json:"pf"`
	Code        string `json:"code"`
	ExpireMode  int    `json:"expireMode"`
}

type wereadLoginWebLoginRequestPayload struct {
	Code string `json:"code"`
	SKey string `json:"skey"`
	Vid  int    `json:"vid"`
}

type wereadLoginSessionInitRequestPayload struct {
	Pf   int    `json:"pf"`
	Rt   string `json:"rt"`
	SKey string `json:"skey"`
	Vid  int    `json:"vid"`
}

func WereadGetLoginInfo(c *gin.Context) {
	var q wereadLoginResponse

	if err := c.Bind(&q); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{
			ErrorCode:    http.StatusBadRequest,
			ErrorMessage: err.Error(),
		})
		return
	}

	var res wereadLoginInfoResponse
	resp, err := doWeReadRequest("https://weread.qq.com/web/login/getinfo", q, &res)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	for _, cookie := range resp.Cookies() {
		logrus.Println(cookie.Name, cookie.Value)
	}

	loginResp, err := doWeReadRequest("https://weread.qq.com/web/login/weblogin", wereadLoginWebLoginRequestPayload{
		Code: res.Code,
		SKey: res.Skey,
		Vid:  res.Vid,
	}, nil)

	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	bu, _ := httputil.DumpResponse(loginResp, true)
	logrus.Println("login response", bu)

	initResponse, err := doWeReadRequest("https://weread.qq.com/web/login/session/init", wereadLoginSessionInitRequestPayload{
		Pf:   0,
		Rt:   "",
		SKey: res.Skey,
		Vid:  res.Vid,
	}, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	buf, _ := httputil.DumpResponse(initResponse, true)
	logrus.Println("login response", buf)

	c.JSON(http.StatusOK, res)
}

func doWeReadRequest(path string, payload interface{}, resp interface{}) (*http.Response, error) {
	if payload == nil {
		payload = map[string]string{}
	}
	payloadData, _ := json.Marshal(payload)

	req, err := http.NewRequest(http.MethodPost, path, bytes.NewBuffer(payloadData))

	if err != nil {
		return nil, err
	}
	httpResp, err := http.DefaultClient.Do(req)

	if err != nil {
		return nil, err
	}

	// 不需要解析 body 则直接返回
	if resp == nil {
		return httpResp, nil
	}

	defer httpResp.Body.Close()
	bodyBuf, err := ioutil.ReadAll(httpResp.Body)
	if err != nil {
		return httpResp, err
	}
	if err := json.Unmarshal(bodyBuf, resp); err != nil {
		return httpResp, err
	}
	return httpResp, nil
}
