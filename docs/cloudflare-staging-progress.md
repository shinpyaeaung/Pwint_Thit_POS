# Cloudflare private staging • progress

27 December 2026 • batch 3 • parent `0163bf6` • v1.2.0. Owner plan in Downloads, `PWINT_THIT_POS_CLOUDFLARE_STAGING_MASTER_PLAN.md`, SHA-256 `83fbca1dffc6a5ca804a5adec077fb1ad34e433734f6b1d8bf41fadfd82781bf`. Phase 4 owner mobile acceptance is confirmed. Phase 5 is complete and the final staging state is stopped.

| Phase | Status | Evidence or next gate |
|---|---|---|
| 0 • Audit | COMPLETE | 21 Dec 2026 • `9171cf0` • approved isolation, parent and child [DNS evidence](cloudflare-staging-test-report.md). |
| 1 • Isolated local staging | COMPLETE | 21 Dec 2026 • `e4efe2b` plus scripts/staging and docs. [Tests](cloudflare-staging-test-report.md) passed. |
| 2 • Free DNS and Nginx | COMPLETE | 22 Dec 2026 • Active on Free. Registry and public resolver samples passed. Direct Bryce authority reachability remains a recorded limitation. |
| 3 • Locally managed named tunnel | COMPLETE | 27 Dec 2026 • readiness gate, QUIC/HTTP2, public auth/cache/origin isolation and Ray/timing evidence passed. |
| 4 • Remote acceptance | CONFIRMED | 27 Dec 2026 • owner confirmed Gmail OTP login and POS use from a phone without VPN. No mobile test was repeated in Phase 5. |
| 5 • Operations and final review | COMPLETE | 27 Dec 2026 • Resend configuration, owner identity, stop/restart, persistence, integrity, backup/restore and monitoring checks passed. Connector and VM stopped with the named volume retained. |

The staging backend uses the configured Resend API. The synthetic mailbox remains an isolated offline fixture and is not connected to the gateway. The confirmed owner record is `shinpyaung4@gmail.com`. The route remains DNS-configured and disconnected when the foreground connector is stopped. Production remains NO-GO.

## Phase 5 final state • 27 December 2026

Phase 4 Owner Mobile Acceptance is **CONFIRMED** by the owner. No additional mobile login or OTP delivery test was performed. The staging configuration now uses `RESEND_BASE_URL=https://api.resend.com`, keeps the backend on the project `web` network for outbound HTTPS, and keeps the synthetic mailbox on its private `mail` network without a gateway route.

The dedicated staging stack passed `local.py check`, startup, health and Nginx syntax checks. Anonymous loopback HTTPS returned 401 with `private, no-store`. The backend reached Resend over verified HTTPS without sending an email. Existing synthetic data remained 2 users, 1 supplier, 1 purchase, 3 sales, 1 batch and 4 inventory movements after the stop/restart drill. Integrity and FIFO checks returned zero violations. A temporary PostgreSQL backup restored into a disposable database with 2 users and 3 sales, then the disposable database was removed. The monitor test suite passed all 3 tests.

The final safe state is `pwint-staging` stopped, the foreground connector stopped, the staging listener absent, and `pwint-thit-tunnel-staging_data` retained. No production context, service, database volume or business record was accessed.

## Security cleanup checkpoint • 28 December 2026

The staging VM, services and foreground connector remain stopped. Local Nginx gateway credentials were rotated in the owner-only staging directory, so the previous gateway hashes are no longer accepted. No POS session rows were changed because the database was intentionally left stopped.

The Cloudflare tunnel runtime credential was not rotated or revoked during this stopped-state cleanup. Doing so would require a remote Cloudflare account action and could alter the disconnected route. It remains a follow-up security action.

The exposed Resend key named `Pwint Thit POS` was verified as full-access and unrestricted to all domains. Its 24 dashboard log entries showed only email/domain activity and recent key-management calls. It was revoked. Two unused staging-named keys created during earlier retries were also revoked. Resend currently has no verified sending domain, so no replacement key was created. The revoked key was cleared from the private environment. Bryce DNS reachability remains unresolved. The temporary `api.resend.com` IP pinning remains documented in the staging override and must be reviewed after normal DNS reachability returns.

The staging OTP signing secret was rotated privately, invalidating pending OTP challenges. Existing database-backed POS sessions still require a database-side revoke before the next publication, which was not performed because services remained stopped. Database passwords and the Cloudflare tunnel runtime credential remain pending rotation. Homebrew-installed `age` and `age-keygen` v1.4.0 passed a disposable encrypted backup and restoration round-trip. The owner fixture seed and Phase 5 evidence use the intended owner address. Test-only authentication fixtures continue to use synthetic addresses, and no account was changed.

## Historical Phase 3 and Phase 4 acceptance checkpoint • 27 December 2026

Batch 2 completes Phases 3 and 4. The connector readiness gate reported HTTP 200 with four ready connections before public requests. QUIC and HTTP/2 transport checks passed. Public anonymous, invalid and revoked gateway credentials consistently returned 401 with private no-store. Valid gateway credentials reached the isolated application and then received the expected POS-session 401. The original POS and production volumes remained untouched. The prior timeout did not recur.

Phase 4 used the synthetic owner in a desktop Chromium context and the restricted staff role in a 390px mobile context. Owner OTP login, dashboard, inventory, reports, POS, quote, cash checkout, invoice persistence after reload and logout passed. Staff OTP login, backend permission denial, protected-page denial and mobile no-overflow checks passed. The fixture cash unit was marked as the default sale unit in the isolated synthetic database because the original fixture had both sale units disabled. No application code or production data changed. Keep the connector and stack available until the owner directs the Phase 5 stop procedure.

## 21 December 2026 • earlier review

Owner declined payment details and requested a design review. Master plan updated in Downloads with the original preserved as PWINT_THIT_POS_CLOUDFLARE_STAGING_MASTER_PLAN.pre-nginx-4251bac.md. Phase 2 and Phase 3 remain paused. Batch 2 has zero completed phases. General continuation does not approve the alternative. The previous Access onboarding path is suspended.

Offline Nginx [proof of concept](cloudflare-staging-test-report.md) passed against an isolated mock only. No account, DNS, VM, database or application changes during the review. Pending owner approval of the architecture, actual staging integration, approved Free zone activation, delegation checks and real tunnel eligibility. The DNS mismatch and QA2 remain recorded. No production launch.

## Batch 1 stop

Phase 0 checkpoint e4efe2b. Phase 1 checkpoint titled “ops: verify isolated Phase 1 Mac staging and synthetic OTP checkout”. [Setup](cloudflare-staging-setup.md) and [runbook](cloudflare-staging-runbook.md) document the isolated project and stop procedure. No remote validation yet. Production remains NO-GO.

Wait for “continue next phase”. Resume Phase 2, then Phase 3 only if unblocked. Verify the full private zone inventory and account eligibility first. The owner supplied the conflicting NS lists. Independent lookups confirmed them. Do not modify delegation, DNSSEC or records, or publish a route without separate approval.

## Batch 2 • Phase 2 paused

21 December 2026, main 4251bac. No phase completed this batch. [DNS checks](cloudflare-staging-test-report.md) and private rollback inventory recorded. Safari reached the Cloudflare sign-in page. Owner to sign in privately and leave the dashboard open. Verify account and Free plan terms before setup. Stop at any payment prompt. Obtain the exact allowed identities privately and request approval before persistent security, DNS or delegation changes. No Phase 3 work. Staging VM off, production NO-GO.

### 21 December • Safari sign-in confirmed

Owner signed in. Domains Overview showed no entries. Zero Trust showed its welcome screen. Automatic approval review rejected Get started because it may create account state or begin enrollment. No new zone or plan created. Await approval for pending Free zone setup and Zero Trust onboarding with a team name. Stop before payment details, terms requiring confirmation, policy changes or DNS changes. Continue Phase 2 only. No completed phase this batch.

### 21 December • Free setup authorized, payment prompt reached

Owner approved Free domain addition and beginning Zero Trust Free with pwintthit-pos if available. Paid services, payment entry, nameserver changes and publication remain outside approval. The earlier sign-in and onboarding blocks are superseded. Cloudflare lists the domain on Free. No imported records. Automatic approval review blocked Continue to activation. Zero Trust Free showed a 50-seat limit and requested billing details and overage authorization before team selection. No card, agreement, subscription activation or team name submitted. See [evidence](cloudflare-staging-test-report.md).

Batch 2 remains at Phase 2 with zero phases completed. Await owner decision on the billing prerequisite and specific approval to view the activation step. Keep Z.com unchanged. Do not start a connector or publish any route.

## Security cleanup completion • 28 December 2026

The previous checkpoint is superseded by this record. The staging PostgreSQL container was started alone in the dedicated stopped Colima profile for an isolated maintenance transaction, then stopped with the VM. The `postgres`, `pwint_migrate` and `pwint_api` role passwords were rotated in the database and private mode-600 settings. Fifteen active `app.user_sessions` rows were revoked. The sole active SUPER_ADMIN fixture is still the prior staging address `shinpyaung4@gmail.com`; the newly supplied address did not match. No identity was changed and no business data was modified.

Resend's failed `hta.us.ci` domain was left untouched. The dedicated `mail.pwintthitdistribution.shop` domain is now Verified and Ready on Resend Free. Cloudflare contains exactly the required DKIM TXT record `resend._domainkey.mail`, SPF CNAME `rsend.mail` → `rsend-apne1.forge.rmta.net`, and SPF CNAME `send.mail` → `send.forge.rmta.net`. Resend receiving remains disabled, so no MX record was required. A Sending-access API key restricted to that verified domain is stored only in the private staging environment with sender `otp@mail.pwintthitdistribution.shop`; its value is not recorded here. Dashboard usage showed no unexpected activity for the replacement key.

Cloudflare rotated the `pwint-pos-staging` tunnel token while the tunnel was down. The replacement secret was matched to the existing tunnel and account, stored in the private runtime credential file, and passed the existing ingress/rule validation. The DNS route and nameservers were unchanged. Bryce authority reachability remains unresolved, and the temporary `api.resend.com` IP pinning remains in `scripts/staging/local.yaml` until normal DNS reachability is stable. The public tunnel and all staging services remain disconnected. No OTP, mobile-login or regression tests were repeated.
