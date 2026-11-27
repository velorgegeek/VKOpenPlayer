package grpctransport

import (
	pb "VKOpenPlayer/gen/notifications/v1"
	notifi "VKOpenPlayer/service/notifications"
	"context"
)

type Sender interface {
	SendSms(ctx context.Context, req *notifi.SmsRequest) error
	SendEmail(ctx context.Context, req *notifi.EmailRequest) error
}
type Server struct {
	service Sender
	pb.UnimplementedSenderServiceServer
}

func NewServer(service Sender) *Server {
	return &Server{
		service: service,
	}
}

func (s *Server) Send(ctx context.Context, req *pb.SendRequest) (*pb.SendResponse, error) {
	var err error
	switch req.GetNotification().(type) {
	case *pb.SendRequest_Email:
		request := &notifi.EmailRequest{
			To:      req.GetEmail().To,
			Subject: req.GetEmail().Subject,
			HTML:    req.GetEmail().GetHtml(),
		}
		err = s.service.SendEmail(ctx, request)
	case *pb.SendRequest_Sms:
		return nil, nil
	default:
		//err
	}
	if err != nil {
		return nil, err
	}

	return &pb.SendResponse{}, nil

}
