package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/smtp"
	"os"
	"time"
)

type Mailer struct {
	resendAPIKey string
	host         string
	port         string
	user         string
	pass         string
	from         string
	httpClient   *http.Client
}

func NewMailerFromEnv() *Mailer {
	from := os.Getenv("SMTP_FROM")
	if from == "" {
		from = "AYGD Summit 2027 <onboarding@resend.dev>"
	}
	return &Mailer{
		resendAPIKey: os.Getenv("RESEND_API_KEY"),
		host:         os.Getenv("SMTP_HOST"),
		port:         os.Getenv("SMTP_PORT"),
		user:         os.Getenv("SMTP_USER"),
		pass:         os.Getenv("SMTP_PASS"),
		from:         from,
		httpClient:   &http.Client{Timeout: 8 * time.Second},
	}
}

func (m *Mailer) IsConfigured() bool {
	return m.resendAPIKey != "" || (m.host != "" && m.port != "" && m.user != "" && m.pass != "" && m.from != "")
}

func (m *Mailer) SendConfirmation(to, subject, body string) error {
	if m.resendAPIKey != "" {
		return m.sendViaResend(to, subject, body)
	}
	if !m.IsConfigured() {
		return nil
	}
	addr := fmt.Sprintf("%s:%s", m.host, m.port)
	auth := smtp.PlainAuth("", m.user, m.pass, m.host)
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=\"UTF-8\"\r\n\r\n%s", m.from, to, subject, body)
	return smtp.SendMail(addr, auth, m.from, []string{to}, []byte(msg))
}

func (m *Mailer) sendViaResend(to, subject, htmlBody string) error {
	payload, err := json.Marshal(map[string]any{
		"from":    "AYGD Summit 2027 <onboarding@resend.dev>",
		"to":      []string{to},
		"subject": subject,
		"html":    htmlBody,
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+m.resendAPIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("resend api status: %d", resp.StatusCode)
	}
	return nil
}
