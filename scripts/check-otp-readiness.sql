-- Aggregate evidence only. Pair with an operator sign-off on the intended deployment.
BEGIN READ ONLY;
SET LOCAL statement_timeout='10s';
SELECT count(*) AS active_users,
 count(*) FILTER (WHERE u.email IS NULL OR length(u.email)>254 OR u.email<>btrim(u.email)) AS needs_email_review,
 count(*) FILTER (WHERE EXISTS (
   SELECT 1 FROM app.audit_logs a WHERE a.actor_id=u.id AND a.action='auth.otp_login'
   AND a.created_at>=now()-interval '30 days'
 )) AS recent_otp_users,
 count(*) FILTER (WHERE EXISTS (
   SELECT 1 FROM app.audit_logs a WHERE a.actor_id=u.id AND a.action='auth.login'
   AND a.created_at>=now()-interval '30 days'
 )) AS recent_password_users
FROM app.users u WHERE u.is_active;
ROLLBACK;
