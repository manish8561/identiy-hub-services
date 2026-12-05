package config

import "testing"

func TestLoadReadsSMTPConfiguration(t *testing.T) {
	t.Setenv("SMTP_HOST", "smtp.example.test")
	t.Setenv("SMTP_PORT", "587")
	t.Setenv("SMTP_USERNAME", "mailer@example.test")
	t.Setenv("SMTP_PASSWORD", "test-password")
	t.Setenv("EMAIL_FROM", "Identity Hub <mailer@example.test>")

	cfg := Load()

	if cfg.SMTPHost != "smtp.example.test" {
		t.Fatal("SMTP host environment override was not loaded")
	}
	if cfg.SMTPPort != "587" {
		t.Fatal("SMTP port environment override was not loaded")
	}
	if cfg.SMTPUsername != "mailer@example.test" || cfg.SMTPPassword != "test-password" {
		t.Fatal("SMTP credentials environment overrides were not loaded")
	}
	if cfg.EmailFrom != "Identity Hub <mailer@example.test>" {
		t.Fatal("email sender environment override was not loaded")
	}
}
