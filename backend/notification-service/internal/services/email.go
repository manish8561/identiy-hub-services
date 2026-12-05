package services

import (
	"context"
	"fmt"
	"net/mail"
	"net/smtp"
	"strings"
)

type SMTPEmailSender struct {
	host, port, username, password, from string
}

func NewSMTPEmailSender(host, port, username, password, from string) *SMTPEmailSender {
	return &SMTPEmailSender{host: host, port: port, username: username, password: password, from: from}
}

func (s *SMTPEmailSender) Send(ctx context.Context, recipient, subject, body string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.host == "" || s.from == "" {
		return fmt.Errorf("email transport is not configured")
	}
	if strings.ContainsAny(recipient+s.from+subject, "\r\n") {
		return fmt.Errorf("invalid email message")
	}
	from, err := mail.ParseAddress(s.from)
	if err != nil {
		return fmt.Errorf("invalid email sender: %w", err)
	}
	to, err := mail.ParseAddress(recipient)
	if err != nil {
		return fmt.Errorf("invalid email recipient: %w", err)
	}
	message := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s\r\n", from.String(), to.String(), subject, body)
	var auth smtp.Auth
	if s.username != "" {
		auth = smtp.PlainAuth("", s.username, s.password, s.host)
	}
	return smtp.SendMail(s.host+":"+s.port, auth, from.Address, []string{to.Address}, []byte(message))
}
