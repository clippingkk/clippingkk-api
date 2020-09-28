package model

import (
	"bytes"
	"fmt"
	"html/template"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/dm"
	"github.com/clippingkk/clippingkk-api/config"
	"github.com/sirupsen/logrus"
)

type MailService interface {
	Send(address, code string) error
}

type mailService struct {
	AliDM *dm.Client
}

func NewMailService() MailService {
	dmClient, err := dm.NewClientWithAccessKey("cn-shanghai", config.AliYunAccessKey, config.AliYunAccessKeySecret)
	if err != nil {
		logrus.Println("init aliyun dm service fail with ", err.Error())
	}
	return &mailService{
		AliDM: dmClient,
	}
}

func (m mailService) Send(address, code string) error {
	if config.IsDev {
		return nil
	}
	req := dm.CreateSingleSendMailRequest()

	req.AccountName = "clippingkk@no-reply.annatarhe.com"
	req.ReplyAddress = "iamhele1994@gmail.com"
	req.ReplyToAddress = "true"
	req.AddressType = "1"
	req.ToAddress = address
	req.Subject = "哇~注册成功了哎"

	templ, err := template.New("register").Parse(registerSuccessTemplate)
	if err != nil {
		return err
	}

	urlWithCode := fmt.Sprintf("https://clippingkk-api.annatarhe.com/api/v2/auth/verify?code=%s", code)

	buf := new(bytes.Buffer)
	if err := templ.ExecuteTemplate(buf, "register", urlWithCode); err != nil {
		return err
	}

	req.HtmlBody = buf.String()

	if _, err := m.AliDM.SingleSendMail(req); err != nil {
		return err
	}

	return nil
}
