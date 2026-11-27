package service

import "context"

// MockEmailSender imitates successful email delivery without sending anything.
type MockEmailSender struct{}

func (s *MockEmailSender) Send(ctx context.Context, req EmailRequest) error {
	return nil
}

// SendVerificationCode also allows using this mock as Auth's CodeNotifier.
func (s *MockEmailSender) SendVerificationCode(ctx context.Context, email, code string) error {
	return nil
}

var _ EmailSender = (*MockEmailSender)(nil)
