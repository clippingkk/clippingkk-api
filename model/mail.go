package model

import (
	"log"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/config"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/dm"
)

type MailService interface {
	Send(string) error
}

type mailService struct {
	AliDM *dm.Client
}

func NewMailService() MailService {
	dmClient, err := dm.NewClientWithAccessKey("cn-shanghai", config.AliYunAccessKey, config.AliYunAccessKeySecret)
	if err != nil {
		log.Println("init aliyun dm service fail with ", err.Error())
	}
	return &mailService{
		AliDM: dmClient,
	}
}

func (m mailService) Send(address string) error {
	req := dm.CreateSingleSendMailRequest()

	req.AccountName = "clippingkk@no-reply.annatarhe.com"
	req.ReplyAddress = "iamhele1994@gmail.com"
	req.ReplyToAddress = "true"
	req.AddressType = "1"
	req.ToAddress = address
	req.Subject = "哇~注册成功了哎"
	req.HtmlBody = "<html><h1>success!!!</h1></html>"

	res, err := m.AliDM.SingleSendMail(req)
	if err != nil {
		log.Println("send mail error", err.Error())
		return err
	}

	log.Println("sent email: success: ", res.IsSuccess())
	return nil

}
