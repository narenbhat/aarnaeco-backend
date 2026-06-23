package email

import (
	"context"
	"fmt"
	"net/smtp"

	"github.com/naren/b2b-backend/config"
)

type EmailService interface {
	SendVerificationEmail(ctx context.Context, email, token string) error
	SendPasswordResetEmail(ctx context.Context, email, token string) error
}

type smtpEmailService struct {
	cfg *config.Config
}

func NewEmailService(cfg *config.Config) EmailService {
	return &smtpEmailService{
		cfg: cfg,
	}
}

func (s *smtpEmailService) SendVerificationEmail(ctx context.Context, email, token string) error {
	subject := "Verify your B2B Backend Email"
	body := fmt.Sprintf("Please verify your account using the following token: \n\n%s\n\nOr click the link: http://localhost:8080/api/v1/auth/verify-email?token=%s", token, token)
	return s.sendMail(email, subject, body)
}

func (s *smtpEmailService) SendPasswordResetEmail(ctx context.Context, email, token string) error {
	subject := "Reset your B2B Backend Password"
	body := fmt.Sprintf("Please reset your password using the following token: \n\n%s\n\nOr click the link: http://localhost:8080/api/v1/auth/reset-password?token=%s", token, token)
	return s.sendMail(email, subject, body)
}

func (s *smtpEmailService) sendMail(to, subject, body string) error {
	msg := []byte(fmt.Sprintf("To: %s\r\n"+
		"Subject: %s\r\n"+
		"\r\n"+
		"%s\r\n", to, subject, body))

	// In development, log the email instead of failing if SMTP host is mock
	if s.cfg.AppEnv != "production" {
		fmt.Printf("[MOCK EMAIL] To: %s | Subject: %s | Body: %s\n", to, subject, body)
		return nil
	}

	addr := fmt.Sprintf("%s:%d", s.cfg.SMTPHost, s.cfg.SMTPPort)
	auth := smtp.PlainAuth("", s.cfg.SMTPUser, s.cfg.SMTPPassword, s.cfg.SMTPHost)

	err := smtp.SendMail(addr, auth, s.cfg.SMTPSender, []string{to}, msg)
	if err != nil {
		return fmt.Errorf("failed to send email via SMTP: %w", err)
	}

	return nil
}
