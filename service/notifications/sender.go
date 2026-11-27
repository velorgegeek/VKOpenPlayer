package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/resend/resend-go/v4"
)

var ErrChannelUnavailable = errors.New("notification channel is not configured")

type EmailSender interface {
	Send(ctx context.Context, req EmailRequest) error
}

type SmsSender interface {
	Send(ctx context.Context, req SmsRequest) error
}

type EmailRequest struct {
	To      string
	Subject string
	HTML    string
}

type SmsRequest struct {
	Phone string
	Text  string
}

type SmsSenderService struct{}

func (s *SmsSenderService) Send(ctx context.Context, req SmsRequest) error {
	return ErrChannelUnavailable
}

type EmailSenderService struct {
	client *resend.Client
	from   string
}

func NewSmsSenderService() *SmsSenderService {
	return &SmsSenderService{}
}
func NewEmailSenderService(apiKey, from string) *EmailSenderService {
	return &EmailSenderService{client: resend.NewClient(apiKey), from: from}
}

func (s *EmailSenderService) Send(ctx context.Context, req EmailRequest) error {
	if s.client == nil || s.from == "" {
		return ErrChannelUnavailable
	}
	_, err := s.client.Emails.SendWithContext(ctx, &resend.SendEmailRequest{
		From:    s.from,
		To:      []string{req.To},
		Subject: req.Subject,
		Html:    req.HTML,
	})
	if err != nil {
		return fmt.Errorf("send email through resend: %w", err)
	}
	return nil
}

type Sender struct {
	EmailSender EmailSenderService
	SmsSender   SmsSenderService
}

func NewSender(Email EmailSenderService, Sms SmsSenderService) *Sender {
	return &Sender{EmailSender: Email, SmsSender: Sms}
}

func (s *Sender) SendSms(ctx context.Context, req *SmsRequest) error {
	return s.SmsSender.Send(ctx, *req)
}
func (s *Sender) SendEmail(ctx context.Context, req *EmailRequest) error {
	return s.EmailSender.Send(ctx, *req)
}
