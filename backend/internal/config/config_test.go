package config

import "testing"

func TestLoad(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:secret@localhost:5432/pwint_thit")
	t.Setenv("APP_ENV", "")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("LOG_LEVEL", "")
	c, err := Load()
	if err != nil || c.HTTPAddr != "127.0.0.1:8080" {
		t.Fatalf("defaults: %+v %v", c, err)
	}
	for _, tt := range []struct{ key, value string }{
		{"DATABASE_URL", ""}, {"DATABASE_URL", "https://example.com/db"}, {"DATABASE_URL", "postgres://localhost"},
		{"HTTP_ADDR", "broken"}, {"LOG_LEVEL", "verbose"}, {"APP_ENV", "unknown"},
	} {
		t.Run(tt.key+tt.value, func(t *testing.T) {
			t.Setenv(tt.key, tt.value)
			if _, err := Load(); err == nil {
				t.Fatal("expected invalid configuration to fail")
			}
		})
	}
}

func TestProductionOrigins(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:secret@localhost:5432/test")
	t.Setenv("APP_ENV", "production")
	t.Setenv("HTTP_ADDR", "127.0.0.1:8080")
	t.Setenv("LOG_LEVEL", "info")
	t.Setenv("RESEND_API_KEY", "re_test")
	t.Setenv("OTP_HMAC_SECRET", "12345678901234567890123456789012")
	for _, origin := range []string{"", "http://example.com", "https://example.com/path", "https://user@example.com", "*"} {
		t.Setenv("ALLOWED_ORIGINS", origin)
		if _, err := Load(); err == nil {
			t.Fatalf("accepted unsafe production origin %q", origin)
		}
	}
	t.Setenv("ALLOWED_ORIGINS", "https://example.com")
	cfg, err := Load()
	if err != nil || !cfg.SecureCookie || len(cfg.AllowedOrigins) != 1 {
		t.Fatalf("production configuration: %v", err)
	}
}

func TestDeliveryConfig(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("APP_ENV", "production")
	t.Setenv("ALLOWED_ORIGINS", "https://example.com")
	t.Setenv("RESEND_API_KEY", "fixture")
	t.Setenv("RESEND_FROM_EMAIL", "POS <sender@example.com>")
	t.Setenv("RESEND_BASE_URL", "https://api.resend.com")
	t.Setenv("OTP_HMAC_SECRET", "0123456789abcdef0123456789abcdef")
	if _, err := Load(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ key, value string }{
		{"RESEND_API_KEY", "   "}, {"OTP_HMAC_SECRET", "replace-with-a-random-32-byte-secret"},
		{"OTP_HMAC_SECRET", "                                "}, {"RESEND_FROM_EMAIL", "invalid"},
		{"RESEND_BASE_URL", "http://127.0.0.1:8080"}, {"RESEND_BASE_URL", "https://user@example.com"},
		{"RESEND_BASE_URL", "https://example.com?token=fixture"}, {"RESEND_BASE_URL", "/relative"},
	} {
		t.Run(tc.key, func(t *testing.T) {
			t.Setenv(tc.key, tc.value)
			if _, err := Load(); err == nil {
				t.Fatal("invalid configuration accepted")
			}
		})
	}
	t.Setenv("APP_ENV", "test")
	t.Setenv("RESEND_BASE_URL", "http://127.0.0.1:8080")
	if _, err := Load(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OTP_HMAC_SECRET", "")
	if _, err := Load(); err == nil {
		t.Fatal("sender configured without OTP key")
	}
	t.Setenv("RESEND_API_KEY", "")
	if _, err := Load(); err != nil {
		t.Fatal(err)
	}
}
