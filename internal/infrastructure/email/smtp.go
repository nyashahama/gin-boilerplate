// internal/infrastructure/email/smtp.go
package email

import (
	"fmt"
	config "job-matching/internal/config"
	"job-matching/internal/pkg/logger"

	"net/smtp"
)

type Service interface {
	SendWelcomeEmail(to, name string) error
	SendPasswordResetEmail(to, resetToken string) error
}

type SMTPService struct {
	cfg *config.SMTPConfig
	log *logger.Logger
}

func NewSMTPService(cfg *config.SMTPConfig, log *logger.Logger) Service {
	return &SMTPService{
		cfg: cfg,
		log: log,
	}
}

func (s *SMTPService) SendWelcomeEmail(to, name string) error {
	subject := "Welcome!"
	body := fmt.Sprintf("Hello %s,\n\nWelcome to our platform! We're excited to have you on board.\n\nBest regards,\nThe Team", name)
	return s.sendEmail(to, subject, body)
}

func (s *SMTPService) SendPasswordResetEmail(to, resetToken string) error {
	subject := "Password Reset Request"
	body := fmt.Sprintf("Hello,\n\nYou requested a password reset. Use this token: %s\n\nIf you didn't request this, please ignore this email.\n\nBest regards,\nThe Team", resetToken)
	return s.sendEmail(to, subject, body)
}

func (s *SMTPService) sendEmail(to, subject, body string) error {
	// Skip if SMTP not configured
	if s.cfg.User == "" || s.cfg.Password == "" {
		s.log.Infof("📧 Email would be sent to %s (SMTP not configured)", to)
		return nil
	}

	from := s.cfg.From

	// Setup headers
	headers := make(map[string]string)
	headers["From"] = from
	headers["To"] = to
	headers["Subject"] = subject
	headers["MIME-Version"] = "1.0"
	headers["Content-Type"] = "text/plain; charset=\"utf-8\""

	// Setup message
	message := ""
	for k, v := range headers {
		message += fmt.Sprintf("%s: %s\r\n", k, v)
	}
	message += "\r\n" + body

	// SMTP auth
	auth := smtp.PlainAuth("", s.cfg.User, s.cfg.Password, s.cfg.Host)

	// Send email
	addr := fmt.Sprintf("%s:%s", s.cfg.Host, s.cfg.Port)
	err := smtp.SendMail(addr, auth, from, []string{to}, []byte(message))
	if err != nil {
		s.log.Errorw("Failed to send email", "error", err, "to", to)
		return err
	}

	s.log.Infow("Email sent successfully", "to", to, "subject", subject)
	return nil
}
