-- Keep the same public cooldown for undeliverable sign-in requests. These
-- receipts have no user, address or code and cannot be used for verification.
CREATE TABLE app.otp_response_cooldowns (
 key_hash bytea PRIMARY KEY REFERENCES app.login_throttles(key_hash) ON DELETE CASCADE,
 id uuid NOT NULL DEFAULT gen_random_uuid(),
 expires_at timestamptz NOT NULL DEFAULT (clock_timestamp()+interval '5 minutes'),
 resend_available_at timestamptz NOT NULL DEFAULT (clock_timestamp()+interval '60 seconds')
);
