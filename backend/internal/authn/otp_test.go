package authn_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/authn"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/authz"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/database"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/httpapi"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/migrate"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/password"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/testutil"
)

type otpSender struct {
	sync.Mutex
	codes []string
}

func (s *otpSender) SendOTP(_ context.Context, _ string, code string) error {
	s.Lock()
	defer s.Unlock()
	s.codes = append(s.codes, code)
	return nil
}
func (s *otpSender) code() string { s.Lock(); defer s.Unlock(); return s.codes[len(s.codes)-1] }

func TestEmailOTPLogin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	conn := testutil.Database(t)
	ctx := context.Background()
	if err := migrate.Up(ctx, conn, os.DirFS("../../../database/migrations")); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `INSERT INTO app.users(username,display_name,password_hash,role_code,email) VALUES('otp-owner','OTP Owner',$1,'SUPER_ADMIN','otp-owner@example.com')`, password.DummyHash); err != nil {
		t.Fatal(err)
	}
	sender := &otpSender{}
	q := database.New(conn)
	router := httpapi.New(q, slog.New(slog.NewJSONHandler(io.Discard, nil)), authz.New(q), authn.New(conn, authn.Options{SecureCookie: true, AllowedOrigins: []string{"https://app.test"}, OTPHMACSecret: []byte("test-secret-that-is-long-enough-32-bytes"), EmailSender: sender}))
	request := func(method, path, body string, cookie *http.Cookie, want int) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", "https://app.test")
		r.Header.Set("X-Pwint-Thit-Request", "1")
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s status=%d want=%d body=%s", method, path, w.Code, want, w.Body.String())
		}
		return w
	}
	missing := request("POST", "/api/v1/auth/request-otp", `{"email":"missing@example.com"}`, nil, http.StatusAccepted)
	if strings.Contains(missing.Body.String(), "challenge_id") {
		t.Fatal("user enumeration leaked challenge")
	}
	var sent struct {
		ChallengeID string `json:"challenge_id"`
	}
	body := request("POST", "/api/v1/auth/request-otp", `{"email":"otp-owner@example.com"}`, nil, http.StatusAccepted).Body.Bytes()
	if err := json.Unmarshal(body, &sent); err != nil || sent.ChallengeID == "" {
		t.Fatalf("missing challenge: %s", body)
	}
	repeat := request("POST", "/api/v1/auth/request-otp", `{"email":"otp-owner@example.com"}`, nil, http.StatusAccepted)
	if !strings.Contains(repeat.Body.String(), sent.ChallengeID) || len(sender.codes) != 1 {
		t.Fatal("repeat request replaced the active code during cooldown")
	}
	request("POST", "/api/v1/auth/resend-otp", `{"email":"otp-owner@example.com","challenge_id":"`+sent.ChallengeID+`"}`, nil, http.StatusTooManyRequests)
	wrong := "000000"
	if sender.code() == wrong {
		wrong = "111111"
	}
	request("POST", "/api/v1/auth/verify-otp", `{"email":"otp-owner@example.com","challenge_id":"`+sent.ChallengeID+`","otp":"`+wrong+`"}`, nil, http.StatusUnauthorized)
	code := sender.code()
	verified := request("POST", "/api/v1/auth/verify-otp", `{"email":"otp-owner@example.com","challenge_id":"`+sent.ChallengeID+`","otp":"`+code+`"}`, nil, http.StatusOK)
	cookies := verified.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || !cookies[0].Secure {
		t.Fatal("session cookie is not secure")
	}
	request("GET", "/api/v1/auth/me", "", cookies[0], http.StatusOK)
	request("POST", "/api/v1/auth/verify-otp", `{"email":"otp-owner@example.com","challenge_id":"`+sent.ChallengeID+`","otp":"`+code+`"}`, nil, http.StatusUnauthorized)

	// Advance the challenge deadlines in the disposable database without sleeping.
	body = request("POST", "/api/v1/auth/request-otp", `{"email":"otp-owner@example.com"}`, nil, http.StatusAccepted).Body.Bytes()
	sent.ChallengeID = ""
	if err := json.Unmarshal(body, &sent); err != nil || sent.ChallengeID == "" {
		t.Fatal("missing new challenge")
	}
	if _, err := conn.Exec(ctx, `UPDATE app.email_otp_challenges SET created_at=now()-interval '6 minutes', expires_at=now()-interval '1 minute', resend_available_at=now()-interval '5 minutes' WHERE id=$1`, sent.ChallengeID); err != nil {
		t.Fatal(err)
	}
	payload := `{"email":"otp-owner@example.com","challenge_id":"` + sent.ChallengeID + `"`
	reject := func(value string) {
		request("POST", "/api/v1/auth/verify-otp", payload+`,"otp":"`+value+`"}`, nil, http.StatusUnauthorized)
	}
	reject(sender.code())
	request("POST", "/api/v1/auth/resend-otp", payload+"}", nil, http.StatusAccepted)
	if len(sender.codes) != 3 {
		t.Fatal("expected one fresh code on resend")
	}
	wrong = "000000"
	if sender.code() == wrong {
		wrong = "111111"
	}
	for attempt := 0; attempt < 5; attempt++ {
		reject(wrong)
	}
	reject(sender.code())

}
