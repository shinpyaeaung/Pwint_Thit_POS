# Cloudflare private staging • progress

21 December 2026 • batch 1 • main 9171cf0 • v1.2.0. Owner plan in Downloads, PWINT_THIT_POS_CLOUDFLARE_STAGING_MASTER_PLAN.md, SHA-256 `3db28a9d15b4d9fa0f881bf3354c2576db861cd1049e897d0710ef60d34c49b6`. Resume earliest incomplete phase, at most two completions per authorized batch. Stop at missing evidence or approval.

| Phase | Status | Evidence or next gate |
|---|---|---|
| 0 • Audit | COMPLETE | 21 Dec 2026 • 9171cf0 • approved isolation, parent and child [DNS evidence](cloudflare-staging-test-report.md). Preserve divergent sets for Phase 2 review. |
| 1 • Isolated local staging | COMPLETE | 21 Dec 2026 • e4efe2b plus scripts/staging and docs. [Tests](cloudflare-staging-test-report.md) passed. Lab stopped with volumes retained. |
| 2 • DNS and Access | NOT STARTED | Account eligibility, approved delegation and verified hostname policy |
| 3 • Named Tunnel | NOT STARTED | Explicit publication approval, protection and origin verification |
| 4 • Remote acceptance | NOT STARTED | External network tests and owner feedback |
| 5 • Operations and final review | NOT STARTED | [Runbook](cloudflare-staging-runbook.md), stop drill and decision |

Owner approved 4 GiB RAM, 40 GiB virtual disk, separate Colima and synthetic PostgreSQL, staging.pwintthitdistribution.shop and loopback port 18088. No DNS edits, publication, installations requiring elevation, real mail, paid services or production deployment.

## Batch 1 stop

Phase 0 checkpoint e4efe2b. Phase 1 checkpoint titled “ops: verify isolated Phase 1 Mac staging and synthetic OTP checkout”. [Setup](cloudflare-staging-setup.md) and [runbook](cloudflare-staging-runbook.md) document the isolated project and stop procedure. No remote validation yet. Production remains NO-GO.

Wait for “continue next phase”. Resume Phase 2, then Phase 3 only if unblocked. Verify the full private zone inventory and account eligibility first. The owner supplied the conflicting NS lists. Independent lookups confirmed them. Do not modify delegation, DNSSEC or records, or publish a route without separate approval.
