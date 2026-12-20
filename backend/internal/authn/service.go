package authn

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/authz"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/database"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/password"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/permissions"
)

type DB interface {
	database.DBTX
	Begin(context.Context) (pgx.Tx, error)
}
type Options struct {
	LegacyPasswordLogin bool
	SecureCookie        bool
	AllowedOrigins      []string
	OTPHMACSecret       []byte
	EmailSender         EmailSender
}
type Service struct {
	db          DB
	q           *database.Queries
	options     Options
	hashing     chan struct{}
	otpSecret   []byte
	emailSender EmailSender
}

func New(db DB, options Options) *Service {
	return &Service{db: db, q: database.New(db), options: options, hashing: make(chan struct{}, 4), otpSecret: options.OTPHMACSecret, emailSender: options.EmailSender}
}

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{2,99}$`)
var emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func ValidUsername(s string) bool { return usernamePattern.MatchString(s) }
func ValidEmail(s string) bool    { return len(s) <= 254 && emailPattern.MatchString(s) }

func (s *Service) otpHash(email, code string) []byte {
	h := hmac.New(sha256.New, s.otpSecret)
	_, _ = h.Write([]byte(email + "\x00" + code))
	return h.Sum(nil)
}
func otpCode() (string, error) {
	max := big.NewInt(1000000)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func (s *Service) SameOrigin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead || c.Request.Method == http.MethodOptions {
			c.Next()
			return
		}
		if s == nil {
			fail(c, 503, "authentication_unavailable", "Authentication is unavailable.")
			return
		}
		allowed := false
		for _, origin := range s.options.AllowedOrigins {
			if c.GetHeader("Origin") == origin {
				allowed = true
				break
			}
		}
		if !allowed || c.GetHeader("X-Pwint-Thit-Request") != "1" {
			fail(c, 403, "invalid_origin", "The request origin is not allowed.")
			return
		}
		c.Next()
	}
}
func decode(c *gin.Context, value any) bool {
	if c.ContentType() != "application/json" {
		fail(c, 415, "invalid_content_type", "Send a JSON request.")
		return false
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16*1024)
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(value); err != nil {
		fail(c, 400, "invalid_request", "Check the request fields.")
		return false
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		fail(c, 400, "invalid_request", "Send one JSON object.")
		return false
	}
	return true
}
func (s *Service) PasswordLoginEnabled() bool { return s.options.LegacyPasswordLogin }

func (s *Service) Login(c *gin.Context) {
	if !s.PasswordLoginEnabled() {
		fail(c, http.StatusNotFound, "not_found", "The requested endpoint does not exist.")
		return
	}
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !decode(c, &input) {
		return
	}
	input.Username = strings.TrimSpace(input.Username)
	if !ValidUsername(input.Username) || len(input.Password) > 128 {
		fail(c, 401, "invalid_credentials", "Invalid username or password.")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	if err := s.q.PruneLoginAttempts(ctx); err != nil {
		unavailable(c)
		return
	}
	for _, limit := range []struct {
		key string
		max int32
	}{{"ip:" + c.ClientIP(), 60}, {"user:" + strings.ToLower(input.Username), 10}} {
		hash := sha256.Sum256([]byte(limit.key))
		count, err := s.q.ConsumeLoginAttempt(ctx, hash[:])
		if err != nil {
			unavailable(c)
			return
		}
		if count > limit.max {
			c.Header("Retry-After", "900")
			fail(c, 429, "too_many_attempts", "Too many sign-in attempts. Try again in 15 minutes.")
			return
		}
	}
	select {
	case s.hashing <- struct{}{}:
		defer func() { <-s.hashing }()
	default:
		fail(c, 429, "busy", "Please try again shortly.")
		return
	}
	user, err := s.q.FindLoginUser(ctx, input.Username)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		unavailable(c)
		return
	}
	hash := user.PasswordHash
	if err != nil || !user.IsActive {
		hash = password.DummyHash
	}
	valid := password.Verify(input.Password, hash)
	if !valid || err != nil || !user.IsActive {
		fail(c, 401, "invalid_credentials", "Invalid username or password.")
		return
	}
	raw := make([]byte, 32)
	if _, err = rand.Read(raw); err != nil {
		unavailable(c)
		return
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	tokenHash := sha256.Sum256([]byte(token))
	tx, err := s.db.Begin(ctx)
	if err != nil {
		unavailable(c)
		return
	}
	defer tx.Rollback(context.Background())
	q := s.q.WithTx(tx)
	locked, err := q.LockLoginUser(ctx, user.ID)
	if err != nil {
		unavailable(c)
		return
	}
	if !locked.IsActive || locked.PasswordHash != user.PasswordHash {
		fail(c, 401, "invalid_credentials", "Invalid username or password.")
		return
	}
	if old := authz.Token(c); old != "" {
		h := sha256.Sum256([]byte(old))
		if err = q.RevokeSession(ctx, h[:]); err != nil {
			unavailable(c)
			return
		}
	}
	if _, err = q.CreateSession(ctx, database.CreateSessionParams{UserID: user.ID, TokenHash: tokenHash[:]}); err != nil {
		unavailable(c)
		return
	}
	if err = q.MarkLogin(ctx, user.ID); err != nil {
		unavailable(c)
		return
	}
	if err = audit(ctx, q, user.ID, user.ID, "auth.login", "Session created"); err != nil {
		unavailable(c)
		return
	}
	if err = tx.Commit(ctx); err != nil {
		unavailable(c)
		return
	}
	s.cookie(c, token, 8*60*60)
	c.JSON(200, gin.H{"message": "Signed in."})
}

// Share the address budget across both delivery endpoints. The connection
// budget also bounds traffic behind a proxy without trusting forwarded headers.
func (s *Service) deliveryBudget(c *gin.Context, ctx context.Context, email string) []byte {
	if err := s.q.PruneLoginAttempts(ctx); err != nil {
		unavailable(c)
		return nil
	}
	peer := sha256.Sum256([]byte("otp-peer:" + c.ClientIP()))
	addr := sha256.Sum256([]byte("otp:" + email))
	for _, limit := range []struct {
		key []byte
		max int32
	}{{peer[:], 60}, {addr[:], 5}} {
		n, err := s.q.ConsumeLoginAttempt(ctx, limit.key)
		if err != nil {
			unavailable(c)
			return nil
		}
		if n > limit.max {
			c.Header("Retry-After", "900")
			fail(c, 429, "too_many_attempts", "Too many code requests. Try again later.")
			return nil
		}
	}
	return addr[:]
}

func acceptedOTP(c *gin.Context, id pgtype.UUID, expires, available time.Time) {
	wait := max(0, min(60, int(time.Until(available).Seconds())+1))
	c.JSON(http.StatusAccepted, gin.H{"message": "If the account is registered and active, use the most recent code.", "challenge_id": id, "expires_at": expires.UTC().Format(time.RFC3339), "resend_after_seconds": wait})
}

func (s *Service) RequestOTP(c *gin.Context) {
	var in struct {
		Email string `json:"email"`
	}
	if !decode(c, &in) {
		return
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if !ValidEmail(in.Email) {
		fail(c, 400, "invalid_email", "Enter a valid email address.")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	key := s.deliveryBudget(c, ctx, in.Email)
	if key == nil {
		return
	}
	user, err := s.q.FindActiveUserByEmail(ctx, in.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		receipt, err := s.q.InactiveOTPReceipt(ctx, key)
		if err != nil {
			unavailable(c)
			return
		}
		acceptedOTP(c, receipt.ID, receipt.ExpiresAt.Time, receipt.ResendAvailableAt.Time)
		return
	}
	if err != nil {
		unavailable(c)
		return
	}
	code, err := otpCode()
	if err != nil {
		unavailable(c)
		return
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		unavailable(c)
		return
	}
	defer tx.Rollback(context.Background())
	q := s.q.WithTx(tx)
	// A page reload or second tab must not invalidate the code just sent.
	recent, lookupErr := q.LockRecentOTP(ctx, database.LockRecentOTPParams{UserID: user.ID, Email: in.Email})
	if lookupErr == nil {
		acceptedOTP(c, recent.ID, recent.ExpiresAt.Time, recent.ResendAvailableAt.Time)
		return
	}
	if !errors.Is(lookupErr, pgx.ErrNoRows) {
		unavailable(c)
		return
	}
	if err = q.InvalidateActiveOTPChallenges(ctx, user.ID); err != nil {
		unavailable(c)
		return
	}
	challenge, err := q.CreateOTPChallenge(ctx, database.CreateOTPChallengeParams{UserID: user.ID, Email: in.Email, OtpHash: s.otpHash(in.Email, code)})
	if err != nil {
		unavailable(c)
		return
	}
	if s.emailSender == nil {
		unavailable(c)
		return
	}
	if err = s.emailSender.SendOTP(ctx, in.Email, code); err != nil {
		unavailable(c)
		return
	}
	if err = tx.Commit(ctx); err != nil {
		unavailable(c)
		return
	}
	acceptedOTP(c, challenge.ID, challenge.ExpiresAt.Time, challenge.ResendAvailableAt.Time)
}

func (s *Service) VerifyOTP(c *gin.Context) {
	var in struct {
		Email       string `json:"email"`
		ChallengeID string `json:"challenge_id"`
		OTP         string `json:"otp"`
	}
	if !decode(c, &in) {
		return
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.OTP = strings.TrimSpace(in.OTP)
	if !ValidEmail(in.Email) || len(in.OTP) != 6 || strings.IndexFunc(in.OTP, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
		fail(c, 400, "invalid_code", "Enter the 6-digit verification code.")
		return
	}
	var id pgtype.UUID
	if err := id.Scan(in.ChallengeID); err != nil {
		fail(c, 400, "invalid_challenge", "Request a new verification code.")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	tx, err := s.db.Begin(ctx)
	if err != nil {
		unavailable(c)
		return
	}
	defer tx.Rollback(context.Background())
	q := s.q.WithTx(tx)
	challenge, err := q.LockOTPChallenge(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) || challenge.Email != in.Email || challenge.VerifiedAt.Valid || challenge.VerificationAttempts >= 5 || !challenge.ExpiresAt.Valid || time.Now().After(challenge.ExpiresAt.Time) {
		fail(c, 401, "invalid_code", "That verification code is invalid or expired.")
		return
	}
	if err != nil {
		unavailable(c)
		return
	}
	user, userErr := q.LockOTPUser(ctx, challenge.UserID)
	if userErr != nil || !user.IsActive || !user.Email.Valid || !strings.EqualFold(user.Email.String, in.Email) {
		fail(c, 401, "invalid_code", "That verification code is invalid or expired.")
		return
	}
	if !hmac.Equal(challenge.OtpHash, s.otpHash(in.Email, in.OTP)) {
		if err = q.FailOTPAttempt(ctx, id); err != nil {
			unavailable(c)
			return
		}
		if err = tx.Commit(ctx); err != nil {
			unavailable(c)
			return
		}
		fail(c, 401, "invalid_code", "That verification code is invalid or expired.")
		return
	}
	if err = q.MarkOTPVerified(ctx, id); err != nil {
		unavailable(c)
		return
	}
	token, err := sessionToken()
	if err != nil {
		unavailable(c)
		return
	}
	tokenHash := sha256.Sum256([]byte(token))
	if old := authz.Token(c); old != "" {
		oldHash := sha256.Sum256([]byte(old))
		if err = q.RevokeSession(ctx, oldHash[:]); err != nil {
			unavailable(c)
			return
		}
	}
	if _, err = q.CreateSession(ctx, database.CreateSessionParams{UserID: challenge.UserID, TokenHash: tokenHash[:]}); err != nil {
		unavailable(c)
		return
	}
	if err = q.MarkLogin(ctx, challenge.UserID); err != nil {
		unavailable(c)
		return
	}
	if err = audit(ctx, q, challenge.UserID, challenge.UserID, "auth.otp_login", "Email OTP verified"); err != nil {
		unavailable(c)
		return
	}
	if err = tx.Commit(ctx); err != nil {
		unavailable(c)
		return
	}
	s.cookie(c, token, 8*60*60)
	c.JSON(http.StatusOK, gin.H{"message": "Signed in."})
}

func (s *Service) ResendOTP(c *gin.Context) {
	var in struct {
		Email       string `json:"email"`
		ChallengeID string `json:"challenge_id"`
	}
	if !decode(c, &in) {
		return
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	var id pgtype.UUID
	if !ValidEmail(in.Email) || id.Scan(in.ChallengeID) != nil {
		fail(c, 400, "invalid_challenge", "Request a new verification code.")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	key := s.deliveryBudget(c, ctx, in.Email)
	if key == nil {
		return
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		unavailable(c)
		return
	}
	defer tx.Rollback(context.Background())
	q := s.q.WithTx(tx)
	challenge, err := q.LockOTPChallenge(ctx, id)
	inactive := errors.Is(err, pgx.ErrNoRows)
	available := challenge.ResendAvailableAt
	if inactive {
		available, err = q.LockInactiveOTPReceipt(ctx, database.LockInactiveOTPReceiptParams{KeyHash: key, ID: id})
	}
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !inactive && (challenge.Email != in.Email || challenge.VerifiedAt.Valid)) {
		fail(c, 400, "invalid_challenge", "Request a new verification code.")
		return
	}
	if err != nil {
		unavailable(c)
		return
	}
	if available.Valid && time.Now().Before(available.Time) {
		seconds := int(time.Until(available.Time).Seconds()) + 1
		c.Header("Retry-After", strconv.Itoa(seconds))
		fail(c, 429, "resend_cooldown", "Please wait before requesting another code.")
		return
	}
	if inactive {
		expires, err := q.RefreshInactiveOTPReceipt(ctx, database.RefreshInactiveOTPReceiptParams{KeyHash: key, ID: id})
		if err != nil || tx.Commit(ctx) != nil {
			unavailable(c)
			return
		}
		acceptedOTP(c, id, expires.Time, expires.Time.Add(-4*time.Minute))
		return
	}
	user, err := q.LockOTPUser(ctx, challenge.UserID)
	if err != nil || !user.IsActive || !user.Email.Valid || !strings.EqualFold(user.Email.String, in.Email) {
		fail(c, 400, "invalid_challenge", "Request a new verification code.")
		return
	}
	code, err := otpCode()
	if err != nil {
		unavailable(c)
		return
	}
	updated, err := q.ReplaceOTPChallenge(ctx, database.ReplaceOTPChallengeParams{ID: id, OtpHash: s.otpHash(in.Email, code)})
	if err != nil {
		unavailable(c)
		return
	}
	if s.emailSender == nil || s.emailSender.SendOTP(ctx, in.Email, code) != nil {
		unavailable(c)
		return
	}
	if err = tx.Commit(ctx); err != nil {
		unavailable(c)
		return
	}
	acceptedOTP(c, id, updated.ExpiresAt.Time, updated.ResendAvailableAt.Time)
}

func sessionToken() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}
func (s *Service) Logout(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	if token := authz.Token(c); token != "" {
		hash := sha256.Sum256([]byte(token))
		tx, err := s.db.Begin(ctx)
		if err != nil {
			unavailable(c)
			return
		}
		defer tx.Rollback(context.Background())
		q := s.q.WithTx(tx)
		user, lookup := q.AuthenticateSession(ctx, hash[:])
		if lookup != nil && !errors.Is(lookup, pgx.ErrNoRows) {
			unavailable(c)
			return
		}
		if err = q.RevokeSession(ctx, hash[:]); err != nil {
			unavailable(c)
			return
		}
		if lookup == nil {
			if err = audit(ctx, q, user.ID, user.ID, "auth.logout", "Session revoked"); err != nil {
				unavailable(c)
				return
			}
		}
		if err = tx.Commit(ctx); err != nil {
			unavailable(c)
			return
		}
	}
	s.cookie(c, "", -1)
	c.Status(http.StatusNoContent)
}
func (s *Service) cookie(c *gin.Context, value string, age int) {
	expires := time.Now().Add(8 * time.Hour)
	if age < 0 {
		expires = time.Unix(1, 0)
	}
	http.SetCookie(c.Writer, &http.Cookie{Name: authz.CookieName, Value: value, Path: "/api/v1", MaxAge: age, Expires: expires, HttpOnly: true, Secure: s.options.SecureCookie, SameSite: http.SameSiteStrictMode})
}
func (s *Service) Current(c *gin.Context) {
	user, ok := authz.Principal(c)
	if !ok {
		fail(c, 401, "unauthorized", "Sign in to continue.")
		return
	}
	codes, err := s.q.EffectivePermissions(c.Request.Context(), user.ID)
	if err != nil {
		unavailable(c)
		return
	}
	if codes == nil {
		codes = []string{}
	}
	c.JSON(200, gin.H{"user": gin.H{"id": user.ID, "username": user.Username, "display_name": user.DisplayName, "role": user.RoleCode, "permissions": codes, "legacy_password_login": s.PasswordLoginEnabled()}})
}
func (s *Service) Users(c *gin.Context) {
	rows, err := s.q.ListUsersWithEmail(c.Request.Context())
	if err != nil {
		unavailable(c)
		return
	}
	users := make([]gin.H, 0, len(rows))
	for _, u := range rows {
		users = append(users, gin.H{"id": u.ID, "username": u.Username, "display_name": u.DisplayName, "role": u.RoleCode, "active": u.IsActive, "email": u.Email})
	}
	c.JSON(200, gin.H{"users": users})
}
func (s *Service) CreateStaff(c *gin.Context) {
	var in struct {
		Username    string `json:"username"`
		DisplayName string `json:"display_name"`
		Password    string `json:"password"`
		Email       string `json:"email"`
	}
	if !decode(c, &in) {
		return
	}
	in.Username = strings.TrimSpace(in.Username)
	in.DisplayName = strings.TrimSpace(in.DisplayName)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if !ValidUsername(in.Username) || len(in.DisplayName) == 0 || len(in.DisplayName) > 200 {
		fail(c, 400, "invalid_user", "Enter a valid username and display name.")
		return
	}
	if !s.PasswordLoginEnabled() && in.Password != "" {
		fail(c, 400, "password_disabled", "Create this account using an email address only.")
		return
	}
	if (in.Email != "" || !s.PasswordLoginEnabled()) && !ValidEmail(in.Email) {
		fail(c, 400, "invalid_email", "Enter a valid email address.")
		return
	}
	select {
	case s.hashing <- struct{}{}:
		defer func() { <-s.hashing }()
	default:
		fail(c, 429, "busy", "Please try again shortly.")
		return
	}
	hash := password.DummyHash
	if in.Password != "" {
		var hashErr error
		hash, hashErr = password.Hash(in.Password)
		if hashErr != nil {
			fail(c, 400, "invalid_password", "Use at least 12 characters and at most 128 bytes.")
			return
		}
	}
	ctx := c.Request.Context()
	tx, err := s.db.Begin(ctx)
	if err != nil {
		unavailable(c)
		return
	}
	defer tx.Rollback(context.Background())
	q := s.q.WithTx(tx)
	id, err := q.CreateUserWithEmail(ctx, database.CreateUserWithEmailParams{Username: in.Username, DisplayName: in.DisplayName, PasswordHash: hash, RoleCode: permissions.StaffAdmin, Email: pgtype.Text{String: in.Email, Valid: in.Email != ""}})
	if err != nil {
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == "23505" {
			if pe.ConstraintName == "users_email_ci" {
				fail(c, 409, "email_exists", "That email address is already in use.")
				return
			}
			fail(c, 409, "username_exists", "That username is already in use.")
			return
		}
		unavailable(c)
		return
	}
	actor, _ := authz.Principal(c)
	if err = audit(ctx, q, actor.ID, id, "users.create", "Staff Admin created with no permissions"); err != nil {
		unavailable(c)
		return
	}
	if err = tx.Commit(ctx); err != nil {
		unavailable(c)
		return
	}
	c.JSON(201, gin.H{"id": id})
}
func (s *Service) UserPermissions(c *gin.Context) {
	var id pgtype.UUID
	if err := id.Scan(c.Param("id")); err != nil {
		fail(c, 400, "invalid_user", "Invalid user ID.")
		return
	}
	_, err := s.q.FindUser(c.Request.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(c, 404, "not_found", "User not found.")
		return
	}
	if err != nil {
		unavailable(c)
		return
	}
	codes, err := s.q.EffectivePermissions(c.Request.Context(), id)
	if err != nil {
		unavailable(c)
		return
	}
	if codes == nil {
		codes = []string{}
	}
	c.JSON(200, gin.H{"permissions": codes})
}
func (s *Service) SetPermissions(c *gin.Context) {
	var id pgtype.UUID
	if err := id.Scan(c.Param("id")); err != nil {
		fail(c, 400, "invalid_user", "Invalid user ID.")
		return
	}
	var input struct {
		Permissions []string `json:"permissions"`
	}
	if !decode(c, &input) {
		return
	}
	if input.Permissions == nil {
		fail(c, 400, "invalid_permissions", "Supply a permissions array, including an empty array to revoke all.")
		return
	}
	ctx := c.Request.Context()
	tx, err := s.db.Begin(ctx)
	if err != nil {
		unavailable(c)
		return
	}
	defer tx.Rollback(context.Background())
	q := s.q.WithTx(tx)
	target, err := q.FindUser(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(c, 404, "not_found", "User not found.")
		return
	}
	if err != nil {
		unavailable(c)
		return
	}
	if target.RoleCode != permissions.StaffAdmin {
		fail(c, 400, "fixed_permissions", "Super Admin access cannot be restricted.")
		return
	}
	catalog, err := q.ListPermissions(ctx)
	if err != nil {
		unavailable(c)
		return
	}
	known := map[string]bool{}
	for _, p := range catalog {
		known[p.Code] = true
	}
	seen := map[string]bool{}
	for _, code := range input.Permissions {
		if !known[code] || seen[code] {
			fail(c, 400, "invalid_permissions", "Unknown or duplicate permission.")
			return
		}
		seen[code] = true
	}
	before, err := q.EffectivePermissions(ctx, id)
	if err != nil {
		unavailable(c)
		return
	}
	if err = q.ClearUserPermissions(ctx, id); err != nil {
		unavailable(c)
		return
	}
	actor, _ := authz.Principal(c)
	for _, code := range input.Permissions {
		if err = q.GrantPermission(ctx, database.GrantPermissionParams{UserID: id, PermissionCode: code, GrantedBy: actor.ID}); err != nil {
			unavailable(c)
			return
		}
	}
	change, _ := json.Marshal(map[string]any{"before": before, "after": input.Permissions})
	if err = audit(ctx, q, actor.ID, id, "permissions.replace", string(change)); err != nil {
		unavailable(c)
		return
	}
	if err = tx.Commit(ctx); err != nil {
		unavailable(c)
		return
	}
	c.Status(204)
}
func audit(ctx context.Context, q *database.Queries, actor, target pgtype.UUID, action, reason string) error {
	return q.RecordAuthAudit(ctx, database.RecordAuthAuditParams{ActorID: actor, EntityID: target, Action: action, Reason: pgtype.Text{String: reason, Valid: true}})
}
func unavailable(c *gin.Context) {
	fail(c, 503, "authentication_unavailable", "The service is unavailable. Please try again.")
}
func fail(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"code": code, "message": message, "request_id": c.GetString("request_id")}})
}
