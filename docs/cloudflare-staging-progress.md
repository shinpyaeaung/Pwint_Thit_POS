# Cloudflare private staging • progress

22 December 2026 • batch 2 • main cbde379 • v1.2.0. Owner plan in Downloads, PWINT_THIT_POS_CLOUDFLARE_STAGING_MASTER_PLAN.md, SHA-256 `83fbca1dffc6a5ca804a5adec077fb1ad34e433734f6b1d8bf41fadfd82781bf`. Resume earliest incomplete phase, at most two completions per authorized batch. Stop at missing evidence or approval.

| Phase | Status | Evidence or next gate |
|---|---|---|
| 0 • Audit | COMPLETE | 21 Dec 2026 • 9171cf0 • approved isolation, parent and child [DNS evidence](cloudflare-staging-test-report.md). Preserve divergent sets for Phase 2 review. |
| 1 • Isolated local staging | COMPLETE | 21 Dec 2026 • e4efe2b plus scripts/staging and docs. [Tests](cloudflare-staging-test-report.md) passed. Lab stopped with volumes retained. |
| 2 • Free DNS and Nginx | COMPLETE | 22 Dec 2026 • Active on Free. Registry 4/4, public resolver samples 3/3 and isolated gateway checks passed. See direct DNS limitation below. |
| 3 • Locally managed named tunnel | COMPLETE | 27 Dec 2026 • readiness gate, QUIC/HTTP2, public auth/cache/origin isolation and Ray/timing evidence passed. |
| 4 • Remote acceptance | COMPLETE | 27 Dec 2026 • synthetic owner desktop and restricted staff mobile workflows passed. |
| 5 • Operations and final review | NOT STARTED | [Runbook](cloudflare-staging-runbook.md), stop drill and decision |

Owner approved 4 GiB RAM, 40 GiB virtual disk, separate Colima and synthetic PostgreSQL, staging.pwintthitdistribution.shop and loopback port 18088. The owner separately approved the registrar change. Only a static canary and its DNS route were approved. No real mail, paid services or POS publication.

## Current stop • 27 December 2026

Cloudflare Free DNS now routes staging.pwintthitdistribution.shop to pwint-pos-staging. Keep the connector off. The isolated staging stack and VM are stopped with the synthetic volume retained. Temporary tester credentials were revoked and deleted. The original POS was never connected. [Test results](cloudflare-staging-test-report.md) include the static canary evidence and the actual-app publication failure.

Batch 2 remains at one completed phase. The static canary and transport gates passed. The approved actual-app diagnostic reproduction started the isolated stack, verified loopback gateway credentials and confirmed separate staging images, networks and volume. With sanitized timing enabled, missing, invalid and revoked credentials returned 401 in about 1.0–1.2 seconds. The valid gateway credential reached the backend and received its expected 401, while the gateway status log recorded that request as the only upstream request. Independent Singapore and Los Angeles invalid-credential probes returned 401 with private no-store and verified TLS. The earlier public timeout did not reproduce. The evidence points to a transient edge or connector lifecycle event rather than bcrypt, Nginx authentication, proxy timeout or application behavior. The tunnel was disconnected, diagnostic instrumentation was restored, temporary credentials were revoked and deleted, and the isolated stack and VM were stopped with the synthetic volume retained. Phase 3 remains BLOCKED pending a separate approval to republish after this diagnosis. Phase 4 was not started.

## Phase 3 and Phase 4 completion • 27 December 2026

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
