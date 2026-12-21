# Pwint Thit POS v1.2.0 • production audit

## Phase 12 • Final production review • 21 December 2026

**NO-GO for real transactions.** Owner UAT is accepted. The local application can recover a checkout and restore synthetic records, but the release process cannot yet demonstrate enforced reviews, a verified staging artifact or production recovery. No production deployment is authorized.

Reviewed main `c156d15a663723a14827d8a8956d21740c564850` (v1.2.0). This is a source candidate only. No approved sealed image pair or target host was supplied. The decision supersedes earlier phase snapshots. See [final verification](production-testing-report.md#phase-12-final-verification) and the [launch checklist](production-launch-checklist.md).

### Evidence and changes

* The React/Vite client reaches Go/Gin through Nginx. PostgreSQL 17 stores stock, financial ledgers, sessions and product images. The deployment configuration separates the API and migration roles. See compose.production.yaml, docker/grants.sql and backend/internal/httpapi/router.go. Browser verification used a local Vite proxy.
* Phases 0–4 established the baseline, corrected log handling and input validation, restricted deployed login to OTP, validated immutable movement and financial records and added interrupted checkout recovery. Phase 5 limited inventory cost calculations to the returned page. Since 1e38344 only tests and test configuration changed under backend, database and frontend. No later migration or change to accounting, pricing or FIFO logic was found.
* Phases 6–10 added backup, deployment, monitoring and release checks. Relative to e112c9d the container runtime, packaging, verification and archive scripts changed. Phase 10 retested those images locally after patching packages. The Phase 10 tags identify rehearsal builds and cannot establish the final artifact's identity. Since 354dcda the changes are documentation only.
* Phase 11 recorded owner acceptance without individual printer, device or build evidence. Phase 12 repeated source tests, fault recovery and restore. Checkout replay, competing cashiers, actual batch costs, dated ledger behavior and restore checks support local correctness. No live records were reconciled.
* The Phase 12 short test recorded zero errors in 3,240 calls, with mixed p95 of 26.1, 49.0, 76.4 and 222.3 ms at 5, 10, 25 and 50 clients. Trial **4 vCPU, 8 GiB RAM, 80 GiB SSD** for a small single-host setup. Confirm through sustained staging traffic, real history size, image growth and backup capacity before purchase. Proposed targets and hardware limits are in the [testing report](production-testing-report.md).

### Decision register

No confirmed P0 in the reviewed scope. Q1–Q4, D1, RCV1, PERF1, QA1 and CI1 have local evidence for their original corrections. The following launch risks remain.

| ID | Severity | Evidence and owner action before release |
|---|---|---|
| S1, QA2 | P1 | One new staff session failed in the development browser run. Engineering must investigate session ordering and demonstrate repeatable access on staging. Security and the owner must verify each operator, integration, sender, OTP recovery, edge limits and session revocation under [access controls](security-hardening.md). |
| S2 | P1 | Local source scans passed. Security must review repository history and artifact exposure privately, verify dedicated credentials and scan final application images, database image and host. |
| O1 | P1 | Encrypted recovery matched 82 tables locally. Owner must agree load and recovery targets. Operations must demonstrate sustained performance, scheduled offsite backups, independent retrieval and [role-aware recovery](backup-and-disaster-recovery.md). |
| O2 | P1 | Operations must verify private networking, HTTPS, firewall, clock, grants, Linux service activation and [off-host alerts](operations-runbook.md) with named responders. |
| R1 | P1 | GitHub returned no configured environments or listed runs and reported main unprotected. Repository administrator must enforce required checks and independent reviews. Release engineering must attest the exact artifact, rehearse migration and rollback and collect staging evidence. Owner retains deployment authority. |
| M1 | P2 | Confirm real printer, mobile devices and intended scope on staging. Assistant content remains illustrative. General attachments and stock-taking have no complete workflow verified in this review. Escalate any mandatory gap before launch. |

### Reopening the decision

After separate authorization, follow [release management](release-management.md) and the [deployment guide](production-deployment-guide.md). Verify the sealed digest, restore a protected backup on private staging, drain old writers, apply migrations through 55, refresh grants and verify 13 integrity checks. Exercise OTP, sale, payment, inventory and report reconciliation. Test rollback with compatible previous images or a separate restored cluster and reconcile intervening writes. Keep ingress closed on failure. Repeat affected tests after changes. Close P1 findings with dated evidence, obtain a fresh decision, then request explicit deployment approval.

## Phase 0 • 20 December 2026

**Hold release.** Local workflow tests can establish a regression baseline. They cannot establish operational recovery, load capacity or owner acceptance. No production or business-data changes in this audit.

Clean main at `60f5d35b97beb6a759bf65af8fbb99abe4c2efb2`. README and frontend/package.json agree. Reviewed AGENTS.md, the distribution specification (including the v1.2 overrides), docs/releases/v1.1.md and v1.2.md, NEXT_SESSION_HANDOFF.md, verification.md, authentication.md and code-review-2026-10-27.md against the tree. The November handoff stops at migration 52. This revision also includes migration 53 and email login. Earlier review results do not certify these changes.

### Implementation and boundaries

| Area | Evidence in repository | Coverage and limits |
|---|---|---|
| Client | frontend/src/main.tsx, App.tsx, pages, components/ui, stores/ui.ts, pages/pos/cart.ts | React, Vite, strict TS, Tailwind, Radix-based controls, Query, Motion and Zustand. Light UI. services/api.ts uses same-origin JSON, signals and a mutation header. Unit tests treat truncated success as uncertain and prevent automatic mutation retry. |
| API | backend/cmd/api, internal/httpapi/router.go, authz/authz.go and domain Register methods | Gin, pgx pool, sqlc. Versioned /api/v1, typed status and JSON errors, live and DB health, backend grants for SUPER_ADMIN and STAFF_ADMIN. Query and form validation vary by domain. Full route/permission matrix remains for Phase 2. |
| Accounts and sessions | internal/authn, database/queries/email_otp.sql, frontend/tests/authentication.spec.ts | Email login, session restoration, sign-out and grants. Legacy password API still active and used by business test fixtures. Mock mailbox only. Staff email enrollment, provider failures and production delivery require validation. |
| Catalog through receipt | products, suppliers, purchasing, shipments, receiving, costing and corresponding pages | Products/photos, packaging, suppliers, automatic IDs, dated purchase reversals, staged shipping, allocation, arrival counts, warehouse pricing and receipt implemented. Cost Journey estimates do not post sales. See TestPurchasingIntegration, TestShipmentIntegration, TestReceivingIntegration and purchase-workflow.spec.ts. |
| Inventory and sales | migrations 14–19, 37–39, 46–52 and internal/pos | Stock movements, batch/expiry, separate FIFO layers per warehouse position, transfers, manual corrections, retail/wholesale, approvals, invoices, damage, missing, returns and exchanges. TestTransferCostLayersIntegration and TestPOSIntegration exercise allocations and rollback. Reconciliation after upgrade and simultaneous retries still need dedicated evidence. |
| Finance and reporting | migrations 20–22, 25, 30, 36, 40–44, internal/finance and reports | Credit, customer/supplier payments, funding and accounts, expenses, dashboard, profit and historical reports. Preserve MMK, decimal arithmetic, historical rates, actual landed cost and immutable reversals. Do not generalize the specific account deletion workflow. TestManualStockAccountsIntegration, TestFinanceIntegration and TestReportsIntegration provide fixture coverage only. |
| Partial and demo | migrations 3, 4 and 6, pages/insights/Assistant.tsx | Stock-take and general attachment tables/permissions have no matching complete handler flow identified. Product photos are separate. Assistant returns samples. No live AI or offline checkout assumed. Confirm scope in UAT, do not add modules. |
| Persistence | database/migrations/000001…000053, backend/internal/migrate, scripts/verify-{integrity,cost-layers}.sql | Consecutive checksummed SQL under an advisory lock and transaction. New databases and rollback fixtures tested. No restored production-equivalent migration or independent full reconciliation performed. |
| Runtime | docker-compose.yml, docker/*.Dockerfile, docker/nginx.conf | Multi-stage builds, non-root app services, loopback web and PostgreSQL publications, persistent volume, health checks, migration prerequisite, reverse proxy, 3 MB edge limit and frame restrictions. Local HTTP, shared DB credentials, no evidence of verified external TLS, restore, paging or rollout. |

### Reproduction

Darwin arm64, Node 24.16.0, pinned pnpm 12.3.4, Go launcher 1.27.1 selecting module Go 1.27.3, Gin 1.12.0, pgx 5.11.0, sqlc target 1.31.1. Tracked backend/go.sum and frontend/pnpm-lock.yaml. Installed dependencies used. Local PostgreSQL (Compose image postgres:17-alpine). From repo root with local TEST_DATABASE_URL or local DATABASE_URL, run the targets below in order. scripts/integration.mjs and backend/internal/testutil create random disposable databases and remove only those databases. Browser tests start isolated Go and Vite servers with synthetic fixtures. Production target uses Vite preview of compiled assets, not a TLS or Nginx deployment. No live provider, load, disaster or cloud tests authorized here.

### Prioritized register

All rows open at baseline. P1 blocks launch until accepted evidence is recorded. P2 requires follow-up. No P0 confirmed in this limited review. Later phase numbers indicate dependencies and verification owners.

| ID | Priority | Finding and evidence | Remediation and acceptance |
|---|---|---|---|
| Q1 | P1 | httpapi/router.go records concrete URLs. receiving/transfers.go, reports/handlers.go and cmd/migrate pass raw failure text to logs. DB messages may carry record details. | Phase 1 log route templates, safe error classes and request IDs. Prove sentinel data absent in logs. Review edge logging separately in 7–8. |
| Q2 | P1 | internal/config/config.go accepts malformed provider endpoints and whitespace secrets. A configured sender can run without an HMAC key outside production. | Phase 1 reject unusable settings before serving, test valid local mocks, invalid production combinations and placeholder keys. |
| Q3 | P2 | authn/service.go checks a media type prefix. Login.tsx render reads the clock and oxlint flags purity. | Phase 1 require JSON media type, exercise boundary cases, stabilize countdown state and rerun refresh test and lint. |
| S1 | P1 | authn/service.go, httpapi/router.go, docker/nginx.conf. Shared proxy throttle, distinct unknown-account responses, legacy password path. | Phase 2 verify safe rate isolation, uniform responses, recovery and role boundaries. Owner decides compatibility and staff enrollment before changing access. |
| S2 | P1 | Public main, .env.example and deployment secrets. Limited pattern check of 70 locally reachable commits and filenames found example defaults. No proof of credential safety. | Phase 2 review history, artifacts and dependencies privately. Require dedicated credentials, sender authorization and separate approval for rotation or repository changes. |
| D1 | P1 | scripts/verify-integrity.sql and verify-cost-layers.sql, financial and movement migrations. No candidate upgrade, retry or incident rehearsal in this baseline. | Phases 3–4 verify isolated migrations, reconciliation, concurrent and repeated posting, disconnect and rollback with no duplicate effects. |
| O1 | P1 | No measured operating envelope or verified offsite recovery in repo. | Phases 5–6 agree load, RPO/RTO and storage budget. Measure latency and resource use, restore encrypted backup and reconcile images and ledgers. |
| O2 | P1 | Compose shares initialization role with runtime. Local proxy and health checks alone cannot verify live security or alert delivery. | Phases 7–8 validate least privilege, private networking, domain, HTTPS, approved hosting, rollback, alerts and retention in a safe environment. |
| R1 | P1 | No tracked GitHub pipeline or signed candidate UAT record found. | Phases 9–12 rerun candidate checks, enforce release gates, obtain owner UAT and separate go-live approval. |
| M1 | P2 | Partial and demo surfaces listed above. | Phase 11 verify operator expectations, printing and supported devices. Escalate any required missing workflow for scope approval. |

### Additional scope observations

* Q4 (P2, open). CreateStaff in internal/authn/service.go translates every unique violation into a username conflict. Migration 53 adds a separate email index. Phase 1 should verify that duplicate email and duplicate username give the correct operator feedback.
* S1 also covers optional staff contact fields and unused UpdateUserEmail and PruneOTPChallenges queries in database/queries/email_otp.sql. Verify onboarding and retention requirements before enabling data-changing operations.
* The Phase 0 scan checked names and added text across local refs for common credential markers and sensitive file extensions. It excludes unknown formats, GitHub metadata, unreachable objects and external copies. No secrets or evidence dumps belong in the report.

### Baseline command record

2026-12-20, local Myanmar time. Tests use the revision above.

| Start | Command | Result | Observations |
|---|---|---|---|
| 15:13:49 | make check | PASS | Go race suite (cache permitted), vet, 13 frontend tests, strict TypeScript and Vite build. One non-fatal React purity lint warning Q3. |
| 15:13:53 | make test-integration | PASS | PostgreSQL suite, 25 top-level PASS entries including browser wrapper. Both browser subtests skipped by design here and run separately below. |
| 15:14:01 | make test-e2e | PASS | 36 workflow and 4 account cases across Chromium and selected WebKit suites. |
| 15:16:30 | make test-e2e-production | PASS | 36 workflow and 4 account cases. Finished 15:18:46. |

Phase 0 gate met. No baseline barrier to Phase 1. Q1–Q4 are the code-quality work list. S1–R1 remain launch gates.

## Phase 1 • code quality and architecture • 20 December 2026

Reviewed Phase 0 checkpoint fd2f982 and the Phase 1 changes on top. The issue table above describes the original baseline. The dispositions below supersede those statuses.

| ID | Status | Evidence and residual limits |
|---|---|---|
| Q1 | Resolved for application scope | HTTP logs now use Gin templates or an unmatched label, fixed method categories, server-generated request IDs, status and elapsed time. Reports, transfers and migrations classify failures without driver text. Bootstrap database failures use bounded messages. TestLogOnlyRouteTemplate checks matched IDs, query strings and unknown paths. TestClass checks wrapped and unknown errors. Integration failure fixtures showed categories and route templates without driver messages. Review proxy access logs, test artifacts and retention separately in O2. |
| Q2 | Resolved | Enabling email delivery now requires an independent HMAC secret of at least 32 non-padding bytes. The sample placeholder is rejected. Sender syntax, whitespace and HTTPS endpoint checks fail at startup. HTTP is limited to local test endpoints outside production. TestDeliveryConfig exercises both paths. Configuration syntax cannot establish provider authorization, key entropy or successful delivery. |
| Q3 | Resolved | TestAuthJSONMediaType distinguishes an invalid prefix match from JSON with charset parameters. Login.tsx obtains one response timestamp per mutation and a clock state for both countdowns. Oxlint now emits no purity warning. Production Chromium verified refresh, cleared digits, focus, cooldown and successful sign-in via the disposable mailbox. |
| Q4 | Resolved | TestAuthenticationIntegration checks separate email and username conflict codes, including mixed case. Users.tsx displays the API error. No changes to grants, records or constraints. |

### Review notes and scope

* Strict compiler checks cover frontend/src. Playwright exercises a separate tests directory. The API wrapper forwards cancellation, sends mutation headers and distinguishes unreadable successes. It still uses type assertions at transport boundaries. Keep validation near domain inputs and preserve uncertainty handling and the original request identity for writes.
* Gin request work has a 12 second deadline, readiness 2 seconds, reports and OTP operations up to 10 seconds, Resend client 8 seconds. The API uses 5 second header and 15 second read/write timeouts. pgxpool has 1–10 connections, a 5 second connect timeout, startup ping and deferred Close. SIGINT/SIGTERM start a 10 second shutdown then forced close on failure. TestRequestWorkIsBoundedAndCancelled checks cancellation. Exercise long transactions during restart in Phase 4, since the drain window is shorter than the request deadline.
* Checkout uses a 5 second cleanup context independent of the request. Some other handlers defer Rollback with a background context. Verify cleanup under a broken connection in Phase 4 before generalizing the checkout pattern. Resend closes response bodies. Product image decoding bounds reads and observes cancellation. Migration rows are explicitly closed. No assertion of leak freedom under load.
* Module-specific decoders repeat body limits and validation with different status/error contracts. Keep these local pending contract evidence for consolidation. No removal of legacy login, generated but unused queries or demo screens. No dependency, schema, deployment, business-rule, layout or role changes.
* Development without a sender can still boot. For email testing, replace the example secret with securely generated random material and keep it outside Git. A malformed configuration must be fixed before restarting. No credentials changed or real messages sent in this batch.

### Phase 1 command record

Same local toolchain and disposable test setup as Phase 0. Working tree based on fd2f982, results recorded with the code in the Phase 1 commit.

| Command | Result |
|---|---|
| make check (15:20:45) | PASS including Go race tests, vet, lint, all 13 frontend tests, strict type check and Vite build. |
| make test-integration (15:20:58) | PASS, 26 top-level passes including the wrapper with two intentional browser skips. Browser runs separately. |
| cd backend && go mod verify && go build -trimpath ./... | PASS including all commands and backend packages. |
| go test -count=1 -race ./internal/config ./internal/httpapi ./internal/safelog ./internal/authn -run 'Test(Load\|ProductionOrigins\|DeliveryConfig\|RequestWorkIsBoundedAndCancelled\|LogOnlyRouteTemplate\|Class\|AuthJSONMediaType)$' (backend) | PASS, uncached focused checks. |
| make test-e2e-production (15:21:07–15:23:18) | PASS, 36 workflow and 4 account cases. Development E2E already passed at baseline and was not repeated for Phase 1. |

Phase 1 gate met. Q1–Q4 closed in scope. S1, S2, D1, O1, O2, R1 and M1 remain open. No approval to launch.

## Phase 2 • 2026-12-20

On 1a84773 plus this checkpoint, make check (15:32:13), make test-integration (15:32:44), make test-e2e-production (15:32:54–15:35:10) passed. Browser runs separately in production preview, development mode omitted this phase. See [security report](security-hardening.md). S1 password policy resolved for the application, deployment still requires actual operator and client verification, valid sender, proxy throttling and session review. S2 direct dependency updates passed scans. O2 includes outstanding container package flags. Keep S1, S2 and O2 as P1 release holds for target verification, clean candidate images and fresh credentials. Phase 3 may proceed on disposable databases.

## Phase 3 • 2026-12-20

See [testing record](production-testing-report.md) for the 5e21878-based fixture runs, expected negative controls, corrections and restore limits.

* Database integrity relies on checked numeric types, foreign keys, unique business and request identifiers, immutability triggers and transactional posting. Migrations 1–7 establish core constraints and allocations. Later migrations extend the model without replacing original purchase rates with current rates. Migration 54 adds only response metadata and a cascading reference to short-lived throttles. No applied migration was edited.
* Read committed is the local default. Checkout uses an explicit pgx transaction, a request-scoped advisory lock, actor and payload comparison, deterministic product and inventory locking, and quote revalidation. See backend/internal/pos/service.go and migrations 16–19 and later amendments. Transfers check stock versions under lock. Funding guards in migrations 40–44 serialize balances, with creditor before account for repayments. Cost layers and movement allocations from migrations 48–52 preserve batch lineage and FIFO arrival order. These controls reduce contention risk. They do not rule out deadlocks across all possible workflow combinations. Retain request identities and reconcile uncertain outcomes before retry.
* Read-only metadata inspection of the local version 53 database showed validated constraints and no invalid app indexes. Relevant keys include unique sale requests, partial account/creditor payment indexes and FIFO layer indexes. No speculative index or isolation changes. The test snapshot upgraded and restored through 54. Do not infer production performance from local metadata.
* **O2 remains P1.** The local initialization role has elevated privileges and Compose also uses that role for the API. Do not reuse it in staging or production. Separate the non-login owner, migration identity and non-owner runtime role with explicit schema, table, sequence and function grants. Deny runtime DDL and role/database creation. Verify actual grants and denied operations on the candidate in Phase 7. No existing role was altered.

D1 database regression and synthetic upgrade evidence satisfied for this phase. Incident recovery, target-data reconciliation and disaster-recovery acceptance remain outstanding under Phases 4, 6, 7 and 9.

## Phase 4 • interrupted checkout

**RCV1 • P1 • resolved locally.** Dropping the final response then refreshing POS discarded the in-memory request ID. A cashier could rebuild a posted order. POS.tsx now retains the request UUID per cashier and tab before sending. The POS service, SQL queries and migration 55 serialize recovery with checkout and retire unposted references. See [regressions and recovery procedure](production-testing-report.md). Roll out schema first and drain older writers. Require supervisor reconciliation after tab loss. No changes to pricing, inventory valuation or existing sales. Deployment remains on hold.

## Phase 5 • performance

**PERF1 • P2 • query change verified locally.** In database/queries/receiving.sql, broad inventory searches computed cost for every matching row before pagination. Projecting cost after pagination and permission checks reduced mean statement time from 6.922 to 3.905 ms. All five pages retained the expected quantities and costs. No index, price, accounting, permission or schema change. The 50-user p95 for this route was higher on the second run. Repeat under sustained staging traffic.

**O1 • P1 • open for launch.** [Local workload evidence and proposed targets](production-testing-report.md) cover short synthetic bursts. The pool reached 10 active connections and monthly reporting was the most expensive measured SQL family. Confirm workload and capacity with the owner, measure sustained performance against representative history and verify offsite restoration before release. No infrastructure purchased.

## Phase 6 • O1 remains P1 for launch

[Rehearsal](backup-and-disaster-recovery.md) verified encrypted logical recovery including images, financial history and refusal of existing targets. Operator must approve loss and downtime budgets, activate protected storage and scheduling, verify independent retrieval and repeat with deployment roles. No live backups taken.

## Phase 7 • deployment isolation

**O2 • P1 • local configuration verified, launch checks open.** The production Compose file separates bootstrap, non-login ownership, migration and API roles. Denied operations, private ports, database restart, real checkout and role-aware restore passed in both the deployment work and [test record](production-testing-report.md). Unlike the development stack, the production file requires an external settings file for the documented procedure. Review grants against every workflow on the final candidate. Recheck base images, staging migration and rollback, firewall, trusted TLS and shared OTP limits. S1/S2 require operator access, integration inventory and credential review. O1 still requires offsite verification, sustained load and owner acceptance. No launch approval.

## Phase 8 • O2 remains P1

Local monitoring and outage exercises passed. See [operations](operations-runbook.md) and [testing](production-testing-report.md). Require Linux service activation, independent remote backup verification, off-host uptime and heartbeat checks, retention review and confirmed escalation to approved responders before launch.

## Phase 9 • regression review

**QA1 • P2 • resolved in test scope.** Browser permissions coverage assumed one page. The finance and price tests relied on separate wall-clock readings to represent ordered transactions and valid sessions. The [testing record](production-testing-report.md) documents observed failures, deterministic ordering, added negative controls and passing repeats. No production date or authorization rules changed. Verify clock synchronization on staging and investigate any recurrence before release.

**R1 • P1 • still open.** All four local targets passed after corrections. Candidate pipeline enforcement, actual staging acceptance, owner UAT and go-live approval remain pending. Local regression success does not close the external security or operational gates.

## Phase 10 • release checks

**CI1 • P1 • corrected locally.** Application container findings and shell guard portability addressed. See [scan and failure evidence](production-testing-report.md). Repeat on the approved architecture, review third-party database and host images and confirm storage capacity. Do not promote local rehearsal tags.

**R1 • P1 • open for launch.** Reviewed workflow, read-only permissions, isolated checks, encrypted packaging and explicit review comparisons are prepared. Follow [release management](release-management.md) to configure protected environments and required checks, verify a real failed gate and collect independent review and UAT evidence. No hosted execution or admin changes.

## Phase 11 • 21 December 2026

**R1 • P1 • open.** The [acceptance checklist](production-launch-checklist.md) separates local regression evidence from human results. No owner observations or financial and operational acceptance recorded. The owner and staff should exercise U01–U13 in isolation, report defects and confirm the tested revision. Recheck against the reviewed staging artifact before release. Keep Phase 12 on hold until acceptance.

**Update later on 21 December.** Owner accepted overall UAT and requested Phase 12. This resolves the business acceptance prerequisite. R1 remains open for hosted enforcement, artifact verification, staging and release authorization.
