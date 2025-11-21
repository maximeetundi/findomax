package services

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"time"

	"findomax/backend/internal/config"

	"gopkg.in/gomail.v2"
)

// EmailService handles email sending operations
type EmailService struct {
	config *config.SMTPConfig
	dialer *gomail.Dialer
}

// NewEmailService creates a new email service instance
func NewEmailService(cfg *config.SMTPConfig) *EmailService {
	dialer := gomail.NewDialer(
		cfg.Host,
		cfg.Port,
		cfg.Username,
		cfg.Password,
	)

	return &EmailService{
		config: cfg,
		dialer: dialer,
	}
}

// SendOTP sends an OTP code to the specified email
func (s *EmailService) SendOTP(to, code string) error {
	subject := "Your Findomax OTP Code"
	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: linear-gradient(135deg, #667eea 0%%, #764ba2 100%%); color: white; padding: 30px; text-align: center; border-radius: 10px 10px 0 0; }
        .content { background: #f9f9f9; padding: 30px; border-radius: 0 0 10px 10px; }
        .otp-code { font-size: 32px; font-weight: bold; color: #667eea; text-align: center; padding: 20px; background: white; border-radius: 8px; margin: 20px 0; letter-spacing: 8px; }
        .footer { text-align: center; margin-top: 20px; color: #666; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🔐 Findomax Authentication</h1>
        </div>
        <div class="content">
            <p>Hello,</p>
            <p>You have requested to log in to your Findomax account. Please use the following One-Time Password (OTP) to complete your authentication:</p>
            <div class="otp-code">%s</div>
            <p><strong>This code will expire in 10 minutes.</strong></p>
            <p>If you did not request this code, please ignore this email or contact support if you have concerns.</p>
            <p>Best regards,<br>The Findomax Team</p>
        </div>
        <div class="footer">
            <p>This is an automated message, please do not reply to this email.</p>
        </div>
    </div>
</body>
</html>
	`, code)

	return s.sendEmail(to, subject, body)
}

// SendPasswordReset sends a password reset email
func (s *EmailService) SendPasswordReset(to, resetToken, frontendURL string) error {
	resetLink := fmt.Sprintf("%s/auth/reset-password?token=%s", frontendURL, resetToken)
	
	subject := "Reset Your Findomax Password"
	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: linear-gradient(135deg, #667eea 0%%, #764ba2 100%%); color: white; padding: 30px; text-align: center; border-radius: 10px 10px 0 0; }
        .content { background: #f9f9f9; padding: 30px; border-radius: 0 0 10px 10px; }
        .button { display: inline-block; padding: 15px 30px; background: #667eea; color: white; text-decoration: none; border-radius: 5px; margin: 20px 0; }
        .footer { text-align: center; margin-top: 20px; color: #666; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🔑 Password Reset Request</h1>
        </div>
        <div class="content">
            <p>Hello,</p>
            <p>We received a request to reset your Findomax account password. Click the button below to create a new password:</p>
            <div style="text-align: center;">
                <a href="%s" class="button">Reset Password</a>
            </div>
            <p>Or copy and paste this link into your browser:</p>
            <p style="word-break: break-all; color: #667eea;">%s</p>
            <p><strong>This link will expire in 1 hour.</strong></p>
            <p>If you did not request a password reset, please ignore this email. Your password will remain unchanged.</p>
            <p>Best regards,<br>The Findomax Team</p>
        </div>
        <div class="footer">
            <p>This is an automated message, please do not reply to this email.</p>
        </div>
    </div>
</body>
</html>
	`, resetLink, resetLink)

	return s.sendEmail(to, subject, body)
}

// SendContactMessage sends a contact form message to announcement owner
func (s *EmailService) SendContactMessage(to, senderName, message, announcementTitle string) error {
	subject := fmt.Sprintf("New Contact Message about: %s", announcementTitle)
	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: linear-gradient(135deg, #667eea 0%%, #764ba2 100%%); color: white; padding: 30px; text-align: center; border-radius: 10px 10px 0 0; }
        .content { background: #f9f9f9; padding: 30px; border-radius: 0 0 10px 10px; }
        .message-box { background: white; padding: 20px; border-left: 4px solid #667eea; margin: 20px 0; border-radius: 4px; }
        .footer { text-align: center; margin-top: 20px; color: #666; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>📨 New Message from Findomax</h1>
        </div>
        <div class="content">
            <p>Hello,</p>
            <p>You have received a new message regarding your announcement: <strong>%s</strong></p>
            <p><strong>From:</strong> %s</p>
            <div class="message-box">
                <p><strong>Message:</strong></p>
                <p>%s</p>
            </div>
            <p>Please log in to your Findomax account to respond to this message.</p>
            <p>Best regards,<br>The Findomax Team</p>
        </div>
        <div class="footer">
            <p>This is an automated message, please do not reply to this email.</p>
        </div>
    </div>
</body>
</html>
	`, announcementTitle, senderName, message)

	return s.sendEmail(to, subject, body)
}

// sendEmail is the internal method to send emails
func (s *EmailService) sendEmail(to, subject, htmlBody string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", fmt.Sprintf("%s <%s>", s.config.FromName, s.config.FromAddress))
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", htmlBody)

	if err := s.dialer.DialAndSend(m); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}

// GenerateOTP generates a random 6-digit OTP code
func GenerateOTP() (string, error) {
	max := big.NewInt(1000000)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// GenerateResetToken generates a secure random token for password reset
func GenerateResetToken() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", b), nil
}

// IsOTPExpired checks if an OTP is expired (10 minutes validity)
func IsOTPExpired(createdAt time.Time) bool {
	return time.Now().After(createdAt.Add(10 * time.Minute))
}

// IsResetTokenExpired checks if a reset token is expired (1 hour validity)
func IsResetTokenExpired(createdAt time.Time) bool {
	return time.Now().After(createdAt.Add(1 * time.Hour))
}
