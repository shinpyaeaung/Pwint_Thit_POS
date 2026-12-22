# Cloudflare private staging • progress

22 December 2026 • batch 2 • main 4251bac • v1.2.0. Owner plan in Downloads, PWINT_THIT_POS_CLOUDFLARE_STAGING_MASTER_PLAN.md, SHA-256 `566685d1d8942bb2455e2db775f8ed36291fe1bced58773a0617a55566b82229`. Resume earliest incomplete phase, at most two completions per authorized batch. Stop at missing evidence or approval.

| Phase | Status | Evidence or next gate |
|---|---|---|
| 0 • Audit | COMPLETE | 21 Dec 2026 • 9171cf0 • approved isolation, parent and child [DNS evidence](cloudflare-staging-test-report.md). Preserve divergent sets for Phase 2 review. |
| 1 • Isolated local staging | COMPLETE | 21 Dec 2026 • e4efe2b plus scripts/staging and docs. [Tests](cloudflare-staging-test-report.md) passed. Lab stopped with volumes retained. |
| 2 • Free DNS and Nginx | COMPLETE | 22 Dec 2026 • Active on Free. Registry 4/4, public resolver samples 3/3 and isolated gateway checks passed. See direct DNS limitation below. |
| 3 • Locally managed named tunnel | NOT STARTED | Awaiting provisioning approval. Separate approval required for public routing. |
| 4 • Remote acceptance | NOT STARTED | External network tests and owner feedback |
| 5 • Operations and final review | NOT STARTED | [Runbook](cloudflare-staging-runbook.md), stop drill and decision |

Owner approved 4 GiB RAM, 40 GiB virtual disk, separate Colima and synthetic PostgreSQL, staging.pwintthitdistribution.shop and loopback port 18088. The owner separately approved the registrar change. No public staging record, tunnel, real mail, paid services or production deployment.

## Current stop • 22 December 2026

The owner approved the exact Cloudflare pair. After the [final inventory and DNSSEC checks](cloudflare-staging-test-report.md), Z.com saved bryce.ns.cloudflare.com and laura.ns.cloudflare.com. Confirmed on reload. Private rollback snapshots retained. All four .shop authorities and three sampled public resolvers returned the new pair. Web and mail data remain absent as before. Staging is NXDOMAIN. Do not resubmit or change records. Signed-in dashboard verified Active on Free. Laura answered authoritatively. Direct queries to bryce failed on this network despite successful preflight. Recheck independently before publication. Phase 3 requires separate authorization for provisioning and again for publication.

[Local verification](cloudflare-staging-test-report.md) passed on 127.0.0.1:18443 with the original frontend port removed. No testers remain enabled. Lab stopped with volumes retained. Batch 2 has one completed phase. Only Phase 3 remains in this batch. Earlier approval requests below are historical.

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
