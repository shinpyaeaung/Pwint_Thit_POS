package main

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/config"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/migrate"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/password"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/testutil"
)

func testAPI(t *testing.T, pool *pgxpool.Pool, env, flag, addr string) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	t.Setenv("APP_ENV", env)
	t.Setenv("HTTP_ADDR", addr)
	t.Setenv("ENABLE_LEGACY_PASSWORD_LOGIN", flag)
	t.Setenv("ALLOWED_ORIGINS", "https://app.test")
	t.Setenv("DATABASE_URL", "postgres://localhost/unused")
	t.Setenv("RESEND_API_KEY", "fixture")
	t.Setenv("RESEND_BASE_URL", "https://example.invalid")
	t.Setenv("RESEND_FROM_EMAIL", "sender@example.invalid")
	t.Setenv("OTP_HMAC_SECRET", strings.Repeat("x", 32))
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if (env == "production" || env == "staging") && (!cfg.SecureCookie || cfg.LegacyPasswordLogin) {
		t.Fatal("invalid deployed authentication policy")
	}
	return newRouter(pool, slog.New(slog.NewJSONHandler(io.Discard, nil)), cfg)
}

func direct(r http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://app.test")
	req.Header.Set("X-Pwint-Thit-Request", "1")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestProtectedRoutesRejectAnonymous(t *testing.T) {
	r := testAPI(t, nil, "production", "true", "127.0.0.1:8080")
	count := 0
	for _, route := range r.Routes() {
		switch route.Path {
		case "/api/v1/health", "/api/v1/health/live", "/api/v1/auth/request-otp", "/api/v1/auth/verify-otp", "/api/v1/auth/resend-otp", "/api/v1/auth/logout":
			continue
		}
		w := direct(r, route.Method, route.Path, "{}")
		if w.Code != 401 {
			t.Errorf("%s %s returned %d", route.Method, route.Path, w.Code)
		}
		count++
	}
	t.Logf("protected routes checked: %d", count)
	if count < 100 {
		t.Fatal("incomplete route set")
	}
}

func TestDirectPasswordPolicy(t *testing.T) {
	const loop = "127.0.0.1:8080"
	for _, tc := range []struct{ env, flag, addr string }{
		{"production", "true", loop}, {"staging", "true", loop}, {"development", "", loop}, {"development", "true", "0.0.0.0:8080"}, {"", "true", loop}, {"test", "true", loop},
	} {
		r := testAPI(t, nil, tc.env, tc.flag, tc.addr)
		w := direct(r, "POST", "/api/v1/auth/login", `{"username":"owner","password":"fixture"}`)
		if w.Code != 404 || len(w.Result().Cookies()) != 0 {
			t.Errorf("password route exposed for %q", tc.env)
		}
	}
}

func TestValidPasswordCannotCreateDeployedSession(t *testing.T) {
	ctx := context.Background()
	conn := testutil.Database(t)
	if err := migrate.Up(ctx, conn, os.DirFS("../../../database/migrations")); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(conn.Config().ConnString())
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.Database = conn.Config().Database
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	hash, err := password.Hash("test-only passphrase")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = conn.Exec(ctx, "INSERT INTO app.users(username,display_name,password_hash,role_code,email) VALUES ('owner','Test',$1,'SUPER_ADMIN','owner@example.test')", hash); err != nil {
		t.Fatal(err)
	}
	for _, env := range []string{"production", "staging", "development"} {
		r := testAPI(t, pool, env, "true", "127.0.0.1:8080")
		w := direct(r, "POST", "/api/v1/auth/login", `{"username":"owner","password":"test-only passphrase"}`)
		var sessions int
		if err := conn.QueryRow(ctx, "SELECT count(*) FROM app.user_sessions").Scan(&sessions); err != nil {
			t.Fatal(err)
		}
		if env == "development" {
			if w.Code != 200 || len(w.Result().Cookies()) != 1 || sessions != 1 {
				t.Fatal("opted-in local positive control failed")
			}
		} else if w.Code != 404 || len(w.Result().Cookies()) != 0 || sessions != 0 {
			t.Fatalf("unexpected password access in %s", env)
		}
	}
}
