package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httputil"
	"time"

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

	// 匹配 data 字段
	c.JSON(http.StatusOK, listResponse{
		Count: 1,
		Data:  res,
	})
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
	for i := 0; i < 6; i++ {
		time.Sleep(10 * time.Second)
		resp, err := doWeReadRequest("https://weread.qq.com/web/login/getinfo", q, &res)
		if err != nil {
			c.JSON(http.StatusInternalServerError, errorResponse{
				ErrorCode:    http.StatusInternalServerError,
				ErrorMessage: err.Error(),
			})
			return
		}

		for _, cookie := range resp.Cookies() {
			logrus.Println("cookie: ", cookie.Name, cookie.Value)
		}
		if res.Code != "" {
			break
		}
	}

	if res.Code == "" {
		c.JSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: "code not alive for now",
		})
		return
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
	logrus.Println("login response", string(bu))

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

	_, _ = httputil.DumpResponse(initResponse, true)
	// logrus.Println("login response", string(buf))

	// 匹配 data 字段
	c.JSON(http.StatusOK, listResponse{
		Count: 1,
		Data:  res,
	})
}

func doWeReadRequest(path string, payload interface{}, resp interface{}) (*http.Response, error) {
	if payload == nil {
		payload = map[string]string{}
	}

	payloadData, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, path, bytes.NewBuffer(payloadData))

	if err != nil {
		return nil, err
	}

	req.Header.Add("referer", "https://weread.qq.com/")
	req.Header.Add("user-agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/88.0.4324.182 Safari/537.36")
	req.Header.Add("accept-language", "en,zh;q=0.9,zh-CN;q=0.8,zh-TW;q=0.7")
	req.Header.Add("origin", "https://weread.qq.com")
	b, _ := httputil.DumpRequest(req, true)
	logrus.Println("request", string(b))

	httpResp, err := http.DefaultClient.Do(req)

	if err != nil {
		return nil, err
	}

	// 不需要解析 body 则直接返回
	if resp == nil {
		return httpResp, nil
	}

	defer httpResp.Body.Close()
	bodyBuf, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return httpResp, err
	}
	if err := json.Unmarshal(bodyBuf, resp); err != nil {
		return httpResp, err
	}
	return httpResp, nil
}
