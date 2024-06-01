package model

import (
	"bytes"
	"context"
	"embed"
	_ "embed"
	"fmt"
	"html/template"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/dm"
	"github.com/clippingkk/clippingkk-api/config"
	"github.com/resendlabs/resend-go"
	"github.com/sirupsen/logrus"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

//go:embed alert.html
var alertHTMLTemplate string

//go:embed temp/one-time-passcode.html
var oneTimePasscodeTemplate string

//go:embed emails/*.html
var emailTemplates embed.FS

type MailService interface {
	Send(address, code string) error
	SendPlainTextMessage(address, title, msg string) error
	SendOneTimePasscode(address, otp string) error
	SendFirstUploadMessage(address string) error
	SendExportMailResult(ctx context.Context, address, downloadUrl string, attachments []resend.Attachment) error
	SendExportNotification(ctx context.Context, address string) error
}

type mailService struct {
	tracer       trace.Tracer
	AliDM        *dm.Client
	resendClient *resend.Client
	emailFrom    string
}

func NewMailService() MailService {
	dmClient, err := dm.NewClientWithAccessKey("cn-shanghai", config.AliYunAccessKey, config.AliYunAccessKeySecret)
	if err != nil {
		logrus.Println("init aliyun dm service fail with ", err.Error())
	}

	resendClient := resend.NewClient(config.GetRuntimeConfig().ResendAPIKey)
	return &mailService{
		tracer:       otel.Tracer("email"),
		AliDM:        dmClient,
		resendClient: resendClient,
		emailFrom:    "ClippingKK <clippingkk@no-reply-clippingkk.annatarhe.com>",
	}
}

type activitionMailData struct {
	ActivitionURL string
	To            string
	Now           string
}

//go:embed temp/verify-code.html
var verifyCodeTemplate string

func (m mailService) Send(address, code string) error {
	// if config.IsDev {
	// 	return nil
	// }
	req := dm.CreateSingleSendMailRequest()

	req.AccountName = "clippingkk@no-reply.annatarhe.com"
	req.ReplyAddress = "iamhele1994@gmail.com"
	req.ReplyToAddress = "true"
	req.AddressType = "1"
	req.ToAddress = address
	req.Subject = "哇~注册成功了哎"

	templ, err := template.New("verify").Parse(verifyCodeTemplate)
	if err != nil {
		return err
	}

	urlWithCode := fmt.Sprintf("https://clippingkk-api.annatarhe.com/api/v2/auth/verify?code=%s", code)

	buf := new(bytes.Buffer)
	d := activitionMailData{
		ActivitionURL: urlWithCode,
		To:            address,
		Now:           time.Now().UTC().Format(time.RFC3339),
	}

	// templ.Execute(buf, d)
	if err := templ.Execute(buf, d); err != nil {
		return err
	}

	req.HtmlBody = buf.String()

	if _, err := m.AliDM.SingleSendMail(req); err != nil {
		return err
	}

	return nil
}

type plainTextMailMessage struct {
	Message string
	To      string
	Now     string
}

func (m mailService) SendPlainTextMessage(address, title, msg string) error {
	// if config.IsDev {
	// 	return nil
	// }
	req := dm.CreateSingleSendMailRequest()

	req.AccountName = "clippingkk@no-reply.annatarhe.com"
	req.ReplyAddress = "iamhele1994@gmail.com"
	req.ReplyToAddress = "true"
	req.AddressType = "1"
	req.ToAddress = address
	req.Subject = title

	templ, err := template.New("alert").Parse(alertHTMLTemplate)
	if err != nil {
		return err
	}

	buf := new(bytes.Buffer)
	d := plainTextMailMessage{
		Message: msg,
		To:      address,
		Now:     time.Now().UTC().Format(time.RFC3339),
	}

	// templ.Execute(buf, d)
	if err := templ.Execute(buf, d); err != nil {
		return err
	}

	req.HtmlBody = buf.String()

	if _, err := m.AliDM.SingleSendMail(req); err != nil {
		return err
	}

	return nil
}

type oneTimePasscodePayload struct {
	Text string
	To   string
	Now  string
}

func (m mailService) SendOneTimePasscode(address, otp string) error {
	// if config.IsDev {
	// 	return nil
	// }
	req := dm.CreateSingleSendMailRequest()

	req.AccountName = "clippingkk@no-reply.annatarhe.com"
	req.ReplyAddress = "iamhele1994@gmail.com"
	req.ReplyToAddress = "true"
	req.AddressType = "1"
	req.ToAddress = address
	req.Subject = "[ClippingKK] One Time Passcode"

	templ, err := template.New("one-time-passcode").Parse(oneTimePasscodeTemplate)
	if err != nil {
		return err
	}

	buf := new(bytes.Buffer)
	d := oneTimePasscodePayload{
		Text: otp,
		To:   address,
		Now:  time.Now().UTC().Format(time.RFC3339),
	}

	// templ.Execute(buf, d)
	if err := templ.Execute(buf, d); err != nil {
		return err
	}

	req.HtmlBody = buf.String()

	if _, err := m.AliDM.SingleSendMail(req); err != nil {
		return err
	}

	return nil
}

func (m mailService) SendFirstUploadMessage(address string) error {
	if config.IsDev {
		return nil
	}
	temp, err := emailTemplates.ReadFile("emails/ck-first-clipping-upload.html")
	if err != nil {
		return err
	}

	templ, err := template.New("ck-first-clipping-upload").Parse(string(temp))
	if err != nil {
		return err
	}

	buf := new(bytes.Buffer)
	d := oneTimePasscodePayload{
		Text: "",
		To:   address,
		Now:  time.Now().UTC().Format(time.RFC3339),
	}

	if err := templ.Execute(buf, d); err != nil {
		return err
	}

	params := &resend.SendEmailRequest{
		To:      []string{address},
		From:    m.emailFrom,
		Html:    buf.String(),
		Subject: "[ClippingKK] Congratulations! You've uploaded your first clippings!",
		ReplyTo: m.emailFrom,
	}

	_, err = m.resendClient.Emails.Send(params)
	if err != nil {
		return err
	}
	return nil
}

func (m mailService) SendExportMailResult(ctx context.Context, address, downloadUrl string, attachments []resend.Attachment) error {
	if config.IsDev {
		return nil
	}
	_, span := m.tracer.Start(ctx, "mail.export.email")
	defer span.End()
	temp, err := emailTemplates.ReadFile("emails/ck-export-mail.html")
	if err != nil {
		return err
	}

	templ, err := template.New("ck-export-mail").Parse(string(temp))
	if err != nil {
		return err
	}

	buf := new(bytes.Buffer)
	d := struct {
		DownloadUrl string
	}{
		DownloadUrl: downloadUrl,
	}

	if err := templ.Execute(buf, d); err != nil {
		return err
	}

	params := &resend.SendEmailRequest{
		To:          []string{address},
		From:        m.emailFrom,
		Html:        buf.String(),
		Subject:     "[ClippingKK] Your data export to email is complete!",
		ReplyTo:     m.emailFrom,
		Attachments: attachments,
	}

	resp, err := m.resendClient.Emails.Send(params)
	if err != nil {
		span.RecordError(err)
		return err
	}
	span.SetAttributes(attribute.String("mailId", resp.Id))
	return nil
}

func (m mailService) SendExportNotification(ctx context.Context, address string) error {
	if config.IsDev {
		return nil
	}
	_, span := m.tracer.Start(ctx, "mail.export.notification")
	defer span.End()
	temp, err := emailTemplates.ReadFile("emails/ck-export-common.html")
	if err != nil {
		return err
	}

	templ, err := template.New("ck-export-common").Parse(string(temp))
	if err != nil {
		return err
	}

	buf := new(bytes.Buffer)

	if err := templ.Execute(buf, nil); err != nil {
		return err
	}

	params := &resend.SendEmailRequest{
		To:      []string{address},
		From:    m.emailFrom,
		Html:    buf.String(),
		Subject: "[ClippingKK] Your data export job is complete!",
		ReplyTo: m.emailFrom,
	}

	resp, err := m.resendClient.Emails.Send(params)
	if err != nil {
		span.RecordError(err)
		return err
	}
	span.SetAttributes(attribute.String("mailId", resp.Id))
	return nil
}
