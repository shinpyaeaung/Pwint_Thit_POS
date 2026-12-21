# Operations runbook • Pwint Thit POS

## Install on approved Linux hosts

Use one protected monitoring configuration per environment. The [deployment guide](production-deployment-guide.md) describes the Compose stack. Gin logs UTC-capable structured timestamps, generated request IDs also returned in X-Request-ID, route templates, status and latency. The monitor reads the last five minutes from the API container locally. It stores only counts, fixed alert names and host measurements in the journal. No session, password, raw URL, SQL, request body or email is needed. Nginx access logs are disabled. PostgreSQL statement and parameter logging on ordinary errors is suppressed. Treat all underlying error logs as sensitive.

1. Set a root-owned mode 0600 /etc/pwint/monitor-staging.env with the four literal entries below. Substitute the actual host mount for PostgreSQL storage, published port, current API container name from Compose and backup status path. Use a separate production file. No application credentials belong here. Confirm the name after recreation. Protect the Docker socket as root access.
2. Use the [scheduled encrypted backup](backup-and-disaster-recovery.md) wrapper with the same private BACKUP_STATE directory. The wrapper writes local with the snapshot start as Unix seconds after successful encryption and checksum and flags failed on errors. Only an independent offsite verifier should atomically update offsite with the verified snapshot's original start time after trusted remote readback. Never touch a marker to suppress an alert.
3. Install the templates and run privately first. Connect the approved external incident receiver to systemd failures and the structured alert list. Group repeated alerts by environment and code. Require an independent HTTPS availability check and a missing heartbeat alarm after three minutes to detect host loss. Test acknowledgement, fallback and recovery with both responders. Until configured, the journal and nonzero exit are local signals only. No live destination, timer or remote verifier is configured by this change.

```ini
WEB_PORT=18088
API_CONTAINER=pwint-staging-backend-1
BACKUP_STATE=/var/lib/pwint/staging/status
DATA_DISK=/var/lib/docker
```

```bash
install -m 0644 scripts/ops/systemd/pwint-monitor@.* /etc/systemd/system/
systemctl daemon-reload
systemctl start pwint-monitor@staging.service
journalctl -u pwint-monitor@staging.service --since '10 minutes ago'
systemctl enable --now pwint-monitor@staging.timer
```

## Daily checks and alert response

At opening and close the duty operator checks the last sample, external HTTPS and certificate expiry, database readiness, error counts, backup age and available disk. Compare successful live probes with expected minute samples. Report missing intervals separately. Rolling counts overlap and must not be added together. Record incidents using time, environment, release, alert types and request ID only.

| Signal | Response |
|---|---|
| api_down or missing heartbeat | Verify ingress and /api/v1/health/live privately. Inspect service state, resource exhaustion and recent changes. A failed proxy can mask a live API. Suspend checkout until verified. |
| not_ready | /api/v1/health checks PostgreSQL with a two-second deadline. If live succeeds, inspect database health, free space, connectivity and locks. Avoid restart loops. Verify both probes and reconcile interrupted sales using the [counter procedure](production-testing-report.md). |
| api_errors | Any panic or three non-health HTTP 5xx responses in five minutes. Correlate request IDs and release changes. Halt writes immediately on any stock or financial discrepancy. |
| otp_unavailable or otp_failures | Any OTP 5xx or ten OTP 4xx responses in five minutes. Check database, throttles, mail provider status and sending domain. A 5xx does not isolate the provider. Investigate repeated attempts privately and follow [account recovery](security-hardening.md). Never bypass OTP. |
| backup_failed, local or offsite stale/unverified | Investigate immediately. Check timer, lock, space, keys and independent retrieval. Local threshold 20 minutes, offsite 25 minutes. Escalate a threat to the proposed 30-minute recovery point to the owner. No deletion of the last verified copy. |
| cpu_high, ram_high or disk_high | One-second host CPU or memory at 90%, or disk at 80%. Check sustained pressure, Docker limits, OOM events, slow reports, WAL and backup growth. Escalate disk at 90% or three consecutive CPU/RAM warnings. Never remove database files. |
| monitor_failed, missing logs, probe errors, log_window_truncated | Treat as lost visibility. Check unit permissions, Docker name, log format, Linux procfs and timer. At 50,000 lines the window may undercount. Validate with an independent private probe. |

Proposed escalation — cashier pauses affected operations, contacts the duty engineer and records the incident. Escalate availability, data risk or security incidents immediately to the owner and backup engineer if unacknowledged within five minutes. Require two normal samples plus workflow reconciliation before closing. The owner must confirm contacts, hours and escalation coverage before release.

## Maintenance and privacy

Restrict journal and Docker logs to authorized operators. Compose local logs rotate at 10 MB with three files per service. Configure a bounded persistent journal with a proposed 14-day cap and 256 MB budget on dedicated hosts. Rotate host Nginx errors daily with seven compressed copies. Confirm actual retention and access weekly, including provider logs. Never forward raw logs to chat or tickets. Preserve required business audit records separately. Review capacity, certificate renewal, image patches and alert routing weekly. Rehearse recovery and notification monthly and after configuration changes. During planned work approve a bounded maintenance window, retain probes, drain writers, verify backup, smoke-test and restore alert routing. Follow the [recovery guide](backup-and-disaster-recovery.md) for suspected corruption.

## Phase 12 handover • 21 December 2026

**O2 remains open.** Assign a primary and backup responder before activation. Record private contact details outside Git. Demonstrate an alert and recovery notification reaching an independent destination for an unavailable service, stale backup and low disk. Check time synchronization on the host and database before staff enrollment and after VM restart. Escalate successful login followed by HTTP 401 with sanitized timestamps and request IDs. Preserve revocation controls.

Local Docker storage had only 699 MiB available during review. Browser tests used temporary memory-backed storage. Use a builder with adequate space for images, scan databases, archives and rollback copies. Do not prune business volumes. A passing local monitor suite cannot establish off-host delivery or responder coverage.
