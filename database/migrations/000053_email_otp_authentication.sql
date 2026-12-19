ALTER TABLE app.users ADD COLUMN email text;
ALTER TABLE app.users ADD CONSTRAINT users_email_format CHECK (email IS NULL OR email ~* '^[^@[:space:]]+@[^@[:space:]]+\.[^@[:space:]]+$');
CREATE UNIQUE INDEX users_email_ci ON app.users(lower(email)) WHERE email IS NOT NULL;

CREATE TABLE app.email_otp_challenges (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 user_id uuid NOT NULL REFERENCES app.users(id),
 email text NOT NULL,
 otp_hash bytea NOT NULL CHECK (octet_length(otp_hash)=32),
 expires_at timestamptz NOT NULL,
 resend_available_at timestamptz NOT NULL,
 verification_attempts smallint NOT NULL DEFAULT 0 CHECK (verification_attempts BETWEEN 0 AND 5),
 verified_at timestamptz,
 created_at timestamptz NOT NULL DEFAULT now(),
 CHECK (expires_at > created_at),
 CHECK (resend_available_at >= created_at),
 CHECK (verified_at IS NULL OR verified_at >= created_at)
);
CREATE INDEX email_otp_challenges_user ON app.email_otp_challenges(user_id,created_at DESC);
CREATE INDEX email_otp_challenges_expiry ON app.email_otp_challenges(expires_at) WHERE verified_at IS NULL;
CREATE UNIQUE INDEX email_otp_one_active_per_user ON app.email_otp_challenges(user_id) WHERE verified_at IS NULL;
