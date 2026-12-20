package authn

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type EmailSender interface {
	SendOTP(context.Context, string, string) error
}

type ResendSender struct {
	APIKey  string
	From    string
	BaseURL string
	Client  *http.Client
}

func (s ResendSender) SendOTP(ctx context.Context, to, code string) error {
	if strings.TrimSpace(s.APIKey) == "" || strings.TrimSpace(s.From) == "" {
		return errors.New("resend is not configured")
	}
	base := strings.TrimRight(s.BaseURL, "/")
	if base == "" {
		base = "https://api.resend.com"
	}
	payload, err := json.Marshal(map[string]any{
		"from": s.From, "to": []string{to}, "subject": "Your Pwint Thit sign-in code",
		"text": fmt.Sprintf("Your Pwint Thit verification code is %s. It expires in 5 minutes.", code),
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/emails", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.APIKey)
	req.Header.Set("Content-Type", "application/json")
	client := s.Client
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second}
	}
	// Never forward a code or bearer credential to a redirect destination.
	delivery := *client
	delivery.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := delivery.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("resend rejected email with status %d", resp.StatusCode)
	}
	return nil
}
