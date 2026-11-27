package client

import (
	pb "VKOpenPlayer/gen/notifications/v1"
	"context"
	"fmt"
	"html"
	"time"

	"google.golang.org/grpc"
)

type Client struct {
	rpc pb.SenderServiceClient
}

func NewClient(conn grpc.ClientConnInterface) *Client {
	return &Client{
		rpc: pb.NewSenderServiceClient(conn),
	}
}

func (c *Client) SendVerificationCode(ctx context.Context, email, code string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	request := &pb.SendRequest{
		Notification: &pb.SendRequest_Email{
			Email: &pb.EmailRequest{
				To:      email,
				Subject: "Подтверждение регистрации",
				Html: "<p>Ваш код: <strong>" +
					html.EscapeString(code) +
					"</strong></p>",
			},
		},
	}
	if _, err := c.rpc.Send(ctx, request); err != nil {
		return fmt.Errorf("send verification notification: %w",
			err)
	}
	return nil
}
