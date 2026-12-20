-- name: FindActiveUserByEmail :one
SELECT id, username, display_name, role_code, is_active, email FROM app.users
WHERE lower(email)=lower($1) AND is_active;

-- name: CreateOTPChallenge :one
INSERT INTO app.email_otp_challenges(user_id,email,otp_hash,expires_at,resend_available_at)
VALUES($1,$2,$3,clock_timestamp()+interval '5 minutes',clock_timestamp()+interval '60 seconds')
RETURNING id,expires_at,resend_available_at;

-- name: InvalidateActiveOTPChallenges :exec
UPDATE app.email_otp_challenges SET verified_at=clock_timestamp()
WHERE user_id=$1 AND verified_at IS NULL;

-- name: LockOTPChallenge :one
SELECT id,user_id,email,otp_hash,expires_at,resend_available_at,verification_attempts,verified_at
FROM app.email_otp_challenges WHERE id=$1 FOR UPDATE;

-- name: LockOTPUser :one
SELECT id, is_active, email FROM app.users WHERE id=$1 FOR UPDATE;

-- name: ReplaceOTPChallenge :one
UPDATE app.email_otp_challenges SET otp_hash=$2,expires_at=clock_timestamp()+interval '5 minutes',resend_available_at=clock_timestamp()+interval '60 seconds',verification_attempts=0,verified_at=NULL
WHERE id=$1 AND verified_at IS NULL AND resend_available_at<=clock_timestamp()
RETURNING id,expires_at,resend_available_at;

-- name: FailOTPAttempt :exec
UPDATE app.email_otp_challenges SET verification_attempts=verification_attempts+1 WHERE id=$1 AND verified_at IS NULL AND verification_attempts<5;

-- name: MarkOTPVerified :exec
UPDATE app.email_otp_challenges SET verified_at=clock_timestamp() WHERE id=$1 AND verified_at IS NULL;

-- name: PruneOTPChallenges :exec
DELETE FROM app.email_otp_challenges WHERE created_at<clock_timestamp()-interval '1 day';

-- name: CreateUserWithEmail :one
INSERT INTO app.users(username,display_name,password_hash,role_code,email) VALUES($1,$2,$3,$4,$5) RETURNING id;

-- name: UpdateUserEmail :exec
UPDATE app.users SET email=$2 WHERE id=$1;

-- name: ListUsersWithEmail :many
SELECT id,username,display_name,role_code,is_active,email FROM app.users ORDER BY lower(username);

-- name: LockRecentOTP :one
SELECT id, expires_at, resend_available_at FROM app.email_otp_challenges
WHERE user_id=$1 AND email=$2 AND verified_at IS NULL
AND resend_available_at > clock_timestamp() FOR UPDATE;

-- name: InactiveOTPReceipt :one
INSERT INTO app.otp_response_cooldowns AS r(key_hash) VALUES ($1)
ON CONFLICT(key_hash) DO UPDATE SET
 id=CASE WHEN r.resend_available_at>now() THEN r.id ELSE excluded.id END,
 expires_at=CASE WHEN r.resend_available_at>now() THEN r.expires_at ELSE excluded.expires_at END,
 resend_available_at=CASE WHEN r.resend_available_at>now() THEN r.resend_available_at ELSE excluded.resend_available_at END
RETURNING id,expires_at,resend_available_at;

-- name: LockInactiveOTPReceipt :one
SELECT resend_available_at FROM app.otp_response_cooldowns WHERE key_hash=$1 AND id=$2 FOR UPDATE;

-- name: RefreshInactiveOTPReceipt :one
UPDATE app.otp_response_cooldowns SET expires_at=DEFAULT,resend_available_at=DEFAULT
WHERE key_hash=$1 AND id=$2 RETURNING expires_at;
