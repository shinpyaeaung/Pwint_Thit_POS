# Phase 3 — Authentication and permissions

The only roles are `SUPER_ADMIN` (full access) and `STAFF_ADMIN` (explicit database grants). Staff accounts start with no grants. Go checks the current grants on every protected request; changes take effect without issuing a new session. Frontend navigation and route checks mirror these controls.

## First account

Set `RESEND_API_KEY`, `RESEND_FROM_EMAIL=onboarding@resend.dev` for domain-free testing, and a random `OTP_HMAC_SECRET` in `.env`. Run `make db-up`, then `make create-admin ADMIN_EMAIL=you@example.com`. The command prompts privately for a legacy password record, while sign-in uses the email OTP. The default username is `admin`. To customize it, run from `backend`: `go run ./cmd/create-admin --username owner --name 'Owner' --email you@example.com` after migrating.

For the running container stack use `docker-compose exec backend ./create-admin --username owner --name 'Owner' --email you@example.com`. Bootstrap refuses if any Super Admin already exists. No application account or default password is seeded. Test accounts only exist in disposable test databases.

With the test sender, use the email address on the Resend account. For other recipients, configure a verified sending domain. Run `make up` after changing backend environment variables. Open the newest message in Gmail if it groups several codes together. Refreshing the same tab restores the pending email, challenge ID and timer deadlines from session storage. The code itself is cleared. Choosing **Use another email** or signing in clears the saved challenge.

The legacy `POST /api/v1/auth/login` endpoint is absent by default. Staging and production ignore any attempt to enable it. Only a loopback-bound API with explicit `APP_ENV=development` and `ENABLE_LEGACY_PASSWORD_LOGIN=true` can enable it through configuration. Compose binds the backend on all container interfaces and does not forward this switch. Isolated test fixtures opt in directly. Do not expose the developer server through a tunnel or shared proxy. Existing hashes are retained. Staff creation in OTP-only mode requires an email and rejects passwords.

See [rollout and operator recovery](security-hardening.md) before changing any deployed environment.

## Session security

Only registered, active users with a configured email can request a six-digit OTP. OTPs use `crypto/rand`, expire after five minutes, are single-use, and are stored only as HMAC-SHA256 digests using `OTP_HMAC_SECRET`. Verification allows five attempts. Requests are throttled per IP and email, and resend is limited to once per 60 seconds. Login creates a random 256-bit opaque session token; PostgreSQL stores only its SHA-256 digest. The browser receives an HttpOnly, SameSite=Strict cookie scoped to `/api/v1`. Sessions expire after eight hours; logout revokes them server-side and clears the cookie. Tokens and OTPs are never stored in localStorage, returned in JSON, or written to logs.

`APP_ENV=staging` or `APP_ENV=production` enables Secure cookies and requires explicit HTTPS `ALLOWED_ORIGINS`, comma-separated without trailing slashes. Serve the frontend and `/api` on the same HTTPS origin. Unsafe requests require a matching Origin and `X-Pwint-Thit-Request: 1`; the frontend adds the header automatically. No cross-origin API access is enabled. The development origins cover localhost/127.0.0.1 on 5173 and 8088.

OTP request throttles persist in PostgreSQL at five requests per normalized email and 60 per connection IP across request and resend in 15 minutes. Behind the current proxy the IP limit is shared because forwarded client IP headers are deliberately untrusted. Redis is not required.

## API

| Method/path (under `/api/v1`) | Access |
| --- | --- |
| POST `/auth/request-otp` | Registered active email; origin protection |
| POST `/auth/verify-otp` | Challenge and six-digit code; origin protection |
| POST `/auth/resend-otp` | Challenge resend with 60-second cooldown; origin protection |
| POST `/auth/logout` | Idempotent session revocation; origin protection |
| GET `/auth/me` | Active session; public user fields and effective permissions |
| GET `/users` | `users.manage` |
| POST `/users` | `users.manage`; creates Staff Admin with no grants |
| GET `/permissions` | `permissions.manage` |
| GET/PUT `/users/:id/permissions` | Super Admin only; PUT replaces the complete grant list |

Permission assignment is owner-only, preventing delegated user managers from granting themselves more access. Super Admin full access cannot be restricted. Unknown/duplicate permission codes are rejected. User creation, grant replacement, login, and logout are audited transactionally. Password hashes/session tokens never appear in user responses or audit data.

## Extending business modules

Go permission constants are centralized in `backend/internal/permissions`; reusable middleware lives in `backend/internal/authz`. Attach `authorization.Require(permissions.ProductsCreate)` at route registration. Do not duplicate permission checks in individual handlers. Sensitive response fields and their query paths will need the corresponding centralized checks when their business modules are implemented.

Migration 000008 adds the requested granular product, purchase, sale-discount, finance, and report codes. Existing legacy codes remain intact; existing relevant grants are copied during migration. This is a one-time compatibility upgrade, not a permanent alias relationship. The frontend catalog is loaded from PostgreSQL; frontend route codes are centralized in `frontend/src/permissions`.

Password reset/recovery, MFA, and business APIs are outside this slice. There is no public self-registration. Existing password hashes remain in the schema for historical compatibility and are not used by the OTP login UI.

## Verification

`make check` runs Go race tests/vet plus frontend lint/build. `make test-integration` validates PostgreSQL-backed authentication, OTP hashing and single-use verification, expiry, revocation, role enforcement, grant updates, audit records, and throttling. `make test-e2e` starts a disposable full stack and tests the browser flows; it does not modify application users.
