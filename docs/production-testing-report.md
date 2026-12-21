# Production testing record

## Batch 2 • Phase 3 • 20 December 2026

Working tree based on 5e21878. Results are local and synthetic, with the same Apple Silicon, Node and pnpm setup as the [baseline](production-readiness-audit.md), Go 1.27.5 and local PostgreSQL 17.11. All write tests used random pwint_test databases. No deployed database was reconciled or restored. Security test details are in [Phase 2](security-hardening.md).

### Data integrity and retries

| Evidence | Expected and observed |
|---|---|
| internal/migrate/migrate_test.go | PASS. Ordered, checksum-protected migration, transactional rollback, exact decimal types, historical rate and allocation consistency, foreign keys, currency and quantity checks, immutable costing, audit and posted records. |
| internal/purchasing, shipments and receiving integration tests | PASS. Stale packaging and quotes rejected. Duplicate purchase, finalization and receipt attempts did not duplicate effects. Supplier overpayment contention, staged fees, arrival quantities, landed amounts, reservations and warehouse dispatch limits exercised. |
| internal/pos/service_test.go, distribution_test.go and pricing_test.go | PASS. Mixed units, retail/wholesale, FIFO values, credit, cash, expiry exclusions, reduced sales, refunds, returns, approval permissions, exact costs and warehouse prices. Two simultaneous submissions plus a retry of the same checkout created one sale, one posting audit, one allocation and one account entry with the expected settlement. Independent competing requests yielded one success and one conflict when stock was insufficient. |
| POS fault injections | PASS. Eleven failure points including audit insert and deferred commit failure. Snapshots now include account entries, cost layers and layer movements alongside stock, sale, payment, approval and audit records. No partial effect in tested scenarios. |
| internal/finance and reports | PASS. Manual stock corrections, duplicate deposits, third-party funding, cash/bank and debt balances, expense reversal, customer collection contention, historical report periods and withholding profit when cost evidence is missing. |
| scripts/verify-integrity.sql and scripts/verify-cost-layers.sql | PASS. Eight financial/stock and five cost-layer diagnostics executed against ten valid fixture states. All counts zero. Two additional deliberately incomplete states each produced exactly one missing FIFO allocation and zero other violations. |

The diagnostics use read-only repeatable-read transactions and decimal comparisons. They test snapshots when present and reconcile linked cost movements. History before cost-layer tracking can lack movement links. Legacy history without invoice JSON is checked through its lines and allocations. These checks do not establish that all possible omitted records can be detected. They perform no repairs.

The first diagnostic run failed on three synthetic invoices. The historical wholesale credit fixture omitted its allocation. The fixture now reads the finalized batch cost when seeding its historical line. Two other tests intentionally insert one uncosted invoice each to verify withheld profit. Both now require clean counts before insertion and the precise error afterward. The original business assertions remain in place.

### Rehearsal and repeatability

Run from the repository root with a local test role allowed to create disposable databases, using scripts/integration.mjs. The optional restore mode requires the same PostgreSQL server as the local Compose service. Never point it at a live environment.

* `TEST_RESTORE_WITH_COMPOSE=1 make test-integration` PASS. The test streams custom-format pg_dump output through memory into pg_restore with a single transaction, distinct generated source and destination names, no owners or ACLs. It compared ordered JSONB rows for all 79 app and migration tables at version 47, upgraded the restored database through 54, exercised legacy transfer reservations, cost identity, FIFO history and returns, then restored and compared 83 tables at version 54. Migration rerun and both SQL diagnostics passed. An initial Go test import collision and an incorrect cleanup order were corrected before the passing run.
* `go test -count=3 -race -v -run '^Test(POSIntegration|ManualStockAccountsIntegration|ReceivingIntegration|PurchasingIntegration|ShipmentIntegration)$' ./internal/pos ./internal/finance ./internal/receiving ./internal/purchasing ./internal/shipments` from backend with a local TEST_DATABASE_URL passed all 15 runs. No Go data race or unhandled database deadlock appeared. This is a bounded concurrency regression, not a load benchmark.
* The restore comparison covers synthetic table contents, not role ownership, ACLs, sequence equality, production scale, backup retention or off-site recovery. Those remain separate release gates. No schema, live balance, inventory, permission or user changes in Phase 3.

### Phase 3 final local regression

20 December 2026 Myanmar time. `make check` at 15:39:42 PASS (Go race and vet, lint, 13 frontend tests, TypeScript and production build). `make test-integration` at 15:39:55 PASS including 30 top-level entries, with two nested browser runs intentionally skipped by the runner. `make test-e2e-production` at 15:40:04–15:42:24 PASS, 36 general and 4 account cases in Chromium and selected WebKit. Development browser mode was not repeated in this test-only phase. No live OTP, public release or business data repairs.

## Batch 3 • Phase 4 • 20 December 2026

Local tests on e1eae52 plus Phase 4 changes. Migration 55 creates a register of closed requests. Apply before starting the new API. Drain old writers before enabling recovery. An older writer would ignore a closure. Never remove closure history to retry a sale.

| Command or case | Actual result |
|---|---|
| make check | PASS, including Go race checks, 13 frontend tests and production build. |
| make test-integration | PASS. Browser subtests intentionally separate. Duplicate concurrent submits and stock contention protected. A deferred trigger raised PostgreSQL disk-full 53100 before commit. The complete transaction snapshot remained unchanged. No disk was filled. Recovery before late delivery gave 409 on the retired request. Unauthorized access rejected. Fake OTP provider failure and recovery passed. |
| make test-e2e-production | PASS 36 + 4 Chromium/WebKit cases. Interrupted success body, retry and dropped response after posting, then refresh and explicit recovery opened the original invoice with one set of financial and stock effects. Production bundle selected for this regression run. |
| python3 -B scripts/isolated/recovery.py | PASS on disposable PostgreSQL 17 and real API. Process kill before commit and database shutdown during checkout each left zero sales, movements, cash receipts and posting audits. Database loss returned 503 while liveness stayed 200 and readiness returned 503. The pool reconnected after restart. A 17 s simulated write stall timed out at 12.00 s and rolled back. |
| Same drill | Recovery waited for the in-flight sale. API restart and database container restart retained the invoice and session. Replay returned the same invoice. Two distinct cashiers competed for seven units, one got 201 and one 409. Recovery was actor-specific. Final totals across both posted sales were eight units sold, zero left, 320,000 MMK received, two movements and two posting audits. All 13 integrity checks passed. |

The Python lab needs Docker, Go and Python 3. It builds in temporary storage, starts its own database on loopback, seeds only fixtures and removes that container and volume on normal exit. These are process and container restarts, simulated client delivery faults and injected storage errors. Physical power loss, full volume failure, WAN performance and live email delivery remain unverified.

### Counter recovery procedure

1. If internet or the server is unavailable, suspend sales. There is no offline queue. Keep the tab open. Do not take payment again or retry in another tab.
2. After reconnecting, retry the same pending checkout or reload POS in the same tab as the same cashier and choose **Check sale status**. Only the request UUID is retained in tab storage. The API locks that request and either opens its invoice or records an immutable, audited closure for an unposted request. Repeat the check if interrupted.
3. Match the posted invoice with the goods and payment before releasing goods. Only rebuild a cart after confirmed closure and reconciliation of any money already received. If the tab, storage, session access or permissions are lost, pause and have an authorized supervisor compare invoices, payment records, actual cash or bank references, inventory and audit history. Escalate any ambiguity. Never edit posted records or blindly resubmit.
4. During email failure, valid sessions can continue while the API is reachable and permissions remain valid. New sign-ins require delivery. Follow [account recovery](security-hardening.md). Never bypass OTP. If storage fails, stop writes, restore capacity under operator control, check readiness and reconcile before resuming.

## Batch 3 • Phase 5 • 20 December 2026

### Reproduction and scope

Run `make check` then `python3 -B scripts/isolated/load.py` from the repository root with Docker running. The lab uses Python threads, Go API on loopback and PostgreSQL 17 Alpine with pg_stat_statements and cgroup v2. Host was an Apple M4 Pro with 12 cores and 24 GiB. Docker reported 2 CPUs and 1.91 GiB. API pool limit was 10. No production records, passwords or email traffic were used. Run separately from the browser suite.

The assumed retail workload has 1,002 products, one warehouse, 100 generated products with opening movements of 100 units each, plus the standard fixture. Each generated product has a PostgreSQL image row using the same 483,991 byte project PNG. Total image payload was 48,399,100 bytes. Setup included 100 single-item sales via the API. A single client warmed up with two rounds (14 requests including one checkout). Measurements used the same database in ascending concurrency, so later reports had more history. Sessions were pre-seeded for distinct synthetic owners.

Each barrier-started client ran five rounds with no think time. Each round included broad catalog and inventory searches, POS lookup, uncached image retrieval, account list and current-month sales report. Rounds 1, 3 and 5 added a quote and a cash checkout against a distinct product per client and a shared cash account. Each request opened a TCP connection. Timing covered send through full body read. Percentiles use nearest ranks. Unexpected status, empty or invalid JSON or wrong image bytes fail the run. See Phase 4 for same-stock contention.

### Results after the inventory change

| Users | Requests | Seconds | Requests/s | p50 / p95 / p99 ms | Errors | Peak connected / active | DB cores avg |
|---:|---:|---:|---:|---|---:|---|---:|
| 5 | 180 | 0.41 | 438.6 | 6.9 / 30.7 / 78.7 | 0 | 5 / 5 | 1.42 |
| 10 | 360 | 0.64 | 558.8 | 10.5 / 51.0 / 86.3 | 0 | 10 / 9 | 1.66 |
| 25 | 900 | 1.46 | 616.8 | 34.8 / 71.5 / 91.3 | 0 | 10 / 9 | 1.62 |
| 50 | 1,800 | 3.95 | 456.1 | 92.1 / 219.7 / 272.7 | 0 | 10 / 10 | 1.69 |

| Operation | API p95 ms at 5 / 10 / 25 / 50 users | SQL mean / max ms, all levels |
|---|---|---|
| Catalog | 25.2 / 61.9 / 47.3 / 146.6 | 6.697 / 24.145 |
| Inventory | 10.4 / 29.2 / 50.7 / 185.5 | 3.905 / 14.728 |
| POS search | 38.3 / 61.2 / 73.5 / 141.3 | 23.166 / 48.151 |
| Image | 6.9 / 9.9 / 40.1 / 110.7 | 1.055 / 8.613 |
| Quote | 17.5 / 22.4 / 59.8 / 162.2 | 13.723 / 151.495 combined with checkout |
| Cash checkout | 93.0 / 122.6 / 116.4 / 253.3 | Same SQL family as quote |
| Accounts | 6.0 / 7.2 / 32.8 / 144.7 | Included in other statements |
| Sales report | 16.6 / 30.8 / 77.4 / 272.7 | 48.098 / 141.590 |

PASS. Zero errors in 3,240 measured calls. The 371 posted invoices including setup and warm-up matched 14,840,000 MMK in receipts and 9,637 remaining units. All 13 reconciliation checks passed. Database size grew from 68,818,611 to 71,784,115 bytes. This excludes WAL and backup capacity. Peak sampled API CPU was 33.2% by ps, RSS 42,608 KiB. Database cgroup memory including cache peaked at 358,572,032 bytes in samples. CPU usage deltas include monitoring overhead. Only 2, 2, 5 and 12 samples per level, so peaks can be missed.

### Findings and capacity

* On 5214c51 with the same workload before the SQL change, inventory SQL averaged 6.922 ms over 450 calls, max 20.284 ms. ListInventory calculated cost for 100 matches while returning 20. Moving the unchanged cost function into the permission-gated page projection cut mean SQL time by 44%. The new check validates costs, quantities and unique coverage over five pages. Inventory API p95 changed from 16.7 / 29.7 / 57.4 / 165.0 ms to the table above. The 50-user tail worsened in this sample. No consistent end-to-end improvement established.
* The largest SQL costs were monthly reporting and POS search. Throughput fell from 617 to 456 requests/s at the final step with all pool slots active. History grew during the sweep, so concurrency alone cannot explain the drop. Profile realistic date ranges and search patterns with staging query plans before changing indexes or raising the connection limit.
* Proposed for owner review at 5–25 concurrent users on staging over 30 minutes with representative history and linked images — at least 50 mixed requests/s, p95 reads under 250 ms, checkout and monthly reports under 1 second, unexpected errors below 0.5%, zero duplicate or inconsistent transactions. Repeat with 50-user bursts, WAN latency, normal cashier permissions, mixed writes and backups running. The short local samples cannot establish sustained capacity or launch acceptance.
* For that assumed small shop workload, trial 4 vCPU, 8 GiB RAM and 80 GiB SSD for an application and database sharing a VPS. This leaves CPU headroom over the roughly 1.7 DB cores observed plus the separate Go process. Memory and disk are provisional allowances for cache, OS, WAL, logs, maintenance and growth. At this image size 10,000 photos alone require about 4.84 GB. Confirm retention, peak registers, image distribution, actual row counts and growth before purchase. Size offsite storage separately.

### Frontend and regression evidence

The production HTML referenced four entry assets totaling 620,264 bytes raw and 188,712 bytes gzip. All 53 JavaScript and CSS assets together were 1,369,483 bytes raw and 424,758 bytes gzip. The latter includes lazy chunks. These are local gzip level 6 estimates, excluding images, HTML and API traffic. Production preview on localhost showed a visible email field at 51 ms after navigation in Chromium. The authenticated product creation form was visible at 830 ms and 366 ms across the two browser runs. These are individual Playwright observations of field visibility under parallel suite load. They include assertion scheduling and do not measure WAN or real-user page speed.

PASS on the Phase 5 working tree based on 5214c51. On 20 December 2026 local time, `make generate` regenerated the sqlc binding. `make check` at 19:08:04 passed including 13 frontend cases and production build. `make test-integration` at 19:08:14 passed including authorized inventory costs and restricted output. Its two browser groups skip by design and both ran via `make test-e2e-production` at 19:08:23–19:10:42 with 36 + 4 passing. Development browser mode omitted in favor of the production bundle. No real mail or deployment tests.

## Batch 4 • Phase 6 • 20 December 2026

1e38344 plus recovery files. PASS python3 -B scripts/isolated/restore.py including corruption checks and 82 table comparisons. See [timings and limits](backup-and-disaster-recovery.md). 19:14:01–19:16:35 PASS make check (13 frontend), make test-integration and make test-e2e-production (36 + 4). Browser subtests intentionally separate. Production preview selected over dev mode. No live data or external storage.

## Batch 4 • Phase 7 • 20 December 2026

0f55178 plus deployment changes. PASS 19:21:14–19:23:48 make check (13 frontend cases), make test-integration and make test-e2e-production (36 + 4 Chromium and WebKit). The integration wrapper skips both browser groups by design and production preview runs them separately. Development browser mode omitted.

* Both existing multi-stage Dockerfiles built locally via docker build with DOCKER_BUILDKIT=0. The Compose plugin and buildx were unavailable, so the lab used standalone docker-compose 5.5.1 and the legacy builder. Use supported BuildKit on a release builder and record approved digests there.
* PASS python3 -B scripts/isolated/deployment.py. Separate disposable staging and production projects passed config checks, startup and 55 migrations as pwint_owner. Only Nginx published on loopback. API and frontend ran non-root. Nginx syntax, health and session succeeded, password route returned 404. As pwint_api, table, role and database creation, migration checksum update and audit deletion were denied. A cash checkout through Nginx, PostgreSQL restart, replay of the same invoice and 13 diagnostics passed in both modes. The second run also verified encrypted recovery into a fresh database with the deployment roles, reapplied grants and one readable sale with zero restored sessions.
* PASS host edge template nginx -t using temporary self-signed paths in a network-disabled Nginx container. Environment validator accepted distinct synthetic files and refused a repeated environment. The lab injected fixture sessions and used no real Resend key. Private network tests do not establish public TLS, sender readiness or provider firewall behavior. No live staging, upgrades of existing clusters, external access or real release rollback tested.

## Batch 5 • Phase 8 • 20 December 2026

f922532 plus monitoring files. PASS make check (13 frontend), make test-integration and make test-e2e-production (36 + 4) from 19:29:32 to 19:32:06. Browser groups run separately by design. Development browser mode deferred to Phase 9. PASS rebuilt Nginx image, python3 -B scripts/ops/test_monitor.py (3 synthetic tests), python3 -B scripts/isolated/deployment.py (both Compose modes). Real PostgreSQL stops made readiness fail while liveness stayed healthy. Recovery cleared the alert. Invalid backup recipient raised backup_failed and successful scheduled encryption cleared it. Remote timestamps and Linux pressure readings simulated. Local Mac host resource readings were excluded from deployment assertions. Target systemd and independent alert delivery remain unverified.

## Batch 5 • Phase 9 regression certification • 20 December 2026

Candidate based on 5a0b1bd with Phase 9 test-only changes. No product code, financial formula, role, permission or migration changed during this phase. Times below are Myanmar local. Host Apple Silicon, Go 1.27.5, Node 24.16.0, pnpm 12.3.4, Chromium and WebKit. Integration tests create and remove random pwint_test databases. Labs use independent PostgreSQL 17 containers. All accounts, sales, stock, keys, email and session data were synthetic. Use age and age-keygen on PATH for the isolated recovery and deployment commands.

### Findings and retests

* 19:33:15 make check and 19:33:21 make test-integration initially passed. At 19:33:30 make test-e2e failed one Chromium permissions case, 41 passed. Two new isolated staff accounts moved the newly created user off the first page (10 of 12 rows visible). Search for the exact username before checking the literal display text, grant, live API access, revocation and denied access. All those assertions remain.
* 19:34:30 make check passed. The 19:34:36 integration repeat returned 409 in a repayment expecting 201. The selected instant had 25 MMK available while the full ledger showed 45 MMK. After anchoring repayments to committed ledger times, five race-enabled finance runs, make check and integration at 19:36:16–19:36:34 passed. A further integration pass at 19:39:10 failed on a collection reversal dated earlier than its source. Both workflows now use a shared fixture timestamp one microsecond beyond the latest relevant ledger entry and fail if the database clock cannot reach it within two seconds. Added explicit premature repayment and reversal rejections. No financial request retries. Five further runs of `go test -race -count=5 -run '^TestManualStockAccountsIntegration$' ./internal/finance` with the disposable database harness passed around 19:40.
* 19:36:43 extra uncached race run returned 401 where an authenticated staff price change should get 403. Session lookup requires creation at or after password change. Distribution and pricing fixtures had sampled separate transaction clocks. The tests now seed exactly at password change, and distribution explicitly asserts 401 one microsecond earlier and 403 at the boundary. Clock movement is a plausible explanation for these intermittent failures. No host clock adjustment was independently measured. Confirm time synchronization and review any recurrence before rollout.
* 19:37:22–19:38:04 PASS `go test -race -count=3 -p=1 ./cmd/api ./internal/authz ./internal/authn ./internal/httpapi ./internal/pos ./internal/migrate` from backend with TEST_DATABASE_URL available. The database harness creates isolated children. Production browser tests use the same browser fixtures as the development rerun. Later Go-only finance and POS fixture edits are outside the browser harness.

### Fault, access and load evidence

| Time | Command | Expected and observed |
|---|---|---|
| 19:33:33–19:33:55 | python3 -B scripts/isolated/recovery.py | PASS. API kill, database loss, rollback, 12.00 s timeout, persistent restart, two cashiers and single posting per request. Exact receipts and 13 diagnostics matched. |
| 19:33:55–19:34:14 | python3 -B scripts/isolated/restore.py | PASS. 82 table digests and 13 diagnostics matched. Bad checksum, truncated encrypted archive with recomputed manifest and existing target refused. Restore 2.13 s, 3.71 s with checks. |
| 19:34:14–19:34:58 | python3 -B scripts/isolated/deployment.py | PASS. Staging and production settings on isolated projects, 55 migrations, five database permission denials per mode, recovery alerts, checkout replay, role-aware encrypted recovery and no restored sessions. |
| 19:36:02–19:38:25 | make test-e2e-production | PASS 38 + 4. Production build, desktop and mobile layouts, Chromium and WebKit, including new phone-size OTP verification on both engines. |
| 19:38:49–19:39:05 | python3 -B scripts/isolated/load.py | PASS. Same Phase 5 profile. 5 / 10 / 25 / 50 clients, p95 27.5 / 57.2 / 78.0 / 238.2 ms, 453 / 548 / 582 / 435 requests per second. Zero errors across 3,240 calls. All 371 synthetic invoices, 14,840,000 MMK receipts, 9,637 remaining units and 13 checks reconciled. Short bursts only. |
| 19:39:18–19:41:44 | make test-e2e | PASS 38 + 4 after the pagination correction. Mobile staff completed reload and paste sign-in using disposable per-address mailboxes. Session available, users API denied. |
| 19:40:23–19:40:30 | make check | PASS race-enabled Go checks, vet, lint, 13 frontend cases, TypeScript and Vite build. |
| 19:40:30–19:40:44 | make test-integration | PASS 30 top-level entries including browser wrapper. Both nested browser groups skipped here by design and run separately in both browser modes. |

The final integration run checked anonymous denial on 161 protected routes, forged identity rejection, active versus disabled accounts, grant/revoke, expiry and session revocation, unavailable authorization, OTP replay, cooldown, fake provider outage and direct password denial in deployment modes. Domain cases independently exercised staff restrictions and privileged actions. Migration tests included ordered upgrades, rollback and synthetic restores. POS covered concurrent stock contention, duplicate requests, audit failure, below-cost approval, FIFO, storage failure and late delivery. Financial tests checked exact balances, historical limits, competing payments and reversals. Negative controls can emit expected classified errors.

Phase 9 local regression gate passed. No physical phones or real mail, external staging, live data reconciliation, sustained target sizing, offsite service, external notification or owner acceptance tested. Recheck the final release with those prerequisites separately.

## Batch 6 • Phase 10 • 20 December 2026

Reviewed e112c9d plus local workflow, image and guard changes. Test images used the base revision tag while the working tree was being verified. They are rehearsal artifacts only. Build a new candidate from the clean reviewed commit before promotion.

* PASS actionlint 1.7.9, bash syntax, frozen offline pnpm install, pnpm audit (registry DNS failure on first attempt, retry clean), go mod verify, govulncheck v1.11.0 and make generate with no sqlc drift. The first attempted scanner module version was unavailable. The workflow pins the successfully tested version.
* PASS bash scripts/ci/verify.sh 19:47:26–19:50:02. Dedicated randomly named Compose stack, make check including 13 frontend tests, make test-integration including 161 anonymous route denials, make test-e2e-production 38 + 4, three monitor tests. Browser wrapper skips by design in integration. Dev preview omitted this phase. The new project was removed.
* Initial package scans failed closed. The Docker VM did not share the host archive path, so the scanner now receives stdin. A volume ran out of space downloading the advisory database. Reused the freshly downloaded database on separate cache storage. Removed only two unused compiler layers from our earlier build. The initial restore retry also failed during fixture setup under disk pressure. No user volumes were removed. Verify Docker disk headroom before further builds.
* Trivy 0.69.3 flagged 16 HIGH package findings in the old backend runtime and 41 HIGH plus 6 CRITICAL in the earlier Nginx runtime. No Go binary findings at those levels. The default package mirror timed out. Pinned patched packages from the signed Alpine 3.23 main repository on the reachable official mirror. Both images now share a minimal base. Nginx runs unprivileged with temporary files under /tmp. PASS bash scripts/ci/package.sh 19:55–19:56 on ARM64 with legacy Docker builder and advisory data dated 20 December. Both saved images had zero HIGH/CRITICAL results at the same threshold and passed checksum verification. No exclusion list. This scan does not certify the database image, other architectures, lower severities or the host.
* PASS python3 -B scripts/isolated/deployment.py 19:56:16–19:56:55 with LAB_RELEASE selecting those two images. Both modes verified non-root Nginx/API, health, DB denials, posted invoice, restart and replay. PASS python3 -B scripts/isolated/restore.py 19:56:55–19:57:10 with 82 table comparisons, 13 diagnostics, recovery 3.06 s including checks.
* Initial gate test showed Bash 3.2 could continue past a failed standalone double-bracket expression under errexit. Added explicit exits to the shell guards including archive validation. PASS bash scripts/ci/test-gates.sh with wrong branch, event, commit, recipient and tampering rejected, encrypted round trip and stale/missing approval comparisons. Hosted review and branch controls were not exercised. No dispatch, release upload, real environment secrets or deployment.

## Phase 11 rehearsal

21 December 2026 • Batch 6 • v1.2.0 • clean main `354dcdaf2b6da4acf5ad0d7e104a0c16312f0dc8`. **At rehearsal time, owner UAT was blocked.** [U01–U13](production-launch-checklist.md) were pending human execution, feedback and explicit financial and operational decisions. No accepted UAT defects recorded.

Local Mac, compiled Vite preview, Go API, synthetic fixtures, mock login delivery and isolated PostgreSQL 17. Colima was stopped. Starting it also brought up the existing shop containers. No test targeted them. Docker storage had 699 MiB free. To reproduce the rehearsal from the repository root, use scripts/ci/verify.sh with a temporary copy of scripts/ci/compose.yaml containing `tmpfs: ["/var/lib/postgresql/data:size=512m"]` under services.postgres. Point the verifier's COMPOSE_FILE at that copy and retain the repository working directory. Keep its random project, loopback port, explicit test URL and cleanup. The RAM database is disposable and cannot demonstrate durability across restarts.

### Observations from synthetic exercises

These checks sample the human checklist. Separate fixtures have different opening figures. See frontend/tests/*.spec.ts and backend integration tests.

| IDs | Expected behavior | Observed in rehearsal |
|---|---|---|
| U01 | Staff see only granted access | authentication and mobile-otp verified restricted routes, grant/revoke and mobile OTP reload. |
| U02–03 | Preserve packaging, generated IDs, historical rates and separate debts | products, purchases, purchase-workflow and supplier-payments exercised the workspace. Transport retained 30,000 MMK due after 20,000 paid on 50,000 and supplier settlement. TestPurchasingIntegration also ran. |
| U04–05 | Receipt and reservations reconcile | shipments showed 55 received, 5 missing and 50 sellable. Review showed 120,800.2468 MMK and 2,416.004936 per unit. Reserving 12 left three cartons plus two bottles. History showed receipt and reservation. Damage history included quarantine and missing. |
| U06 | Preserve batch and add transfer costs at destination | warehouse-transfers matched batch IDs, six units at 110 and source cost 100. TestTransferCostLayersIntegration covered FIFO layers. |
| U07–08 | Deduct base units once and exclude costs from print | shipments checked a 52,000 MMK mixed invoice and 13-unit decrease. Separate print preview inspected visually showed 41,000 due, 50,000 tendered and 9,000 change without internal costs. Physical output and actual devices pending. |
| U09–10 | Apply credit collections and link returns | shipments required credit selection for 300,000 against 500,000. Collection cleared the partial status. Return history and exchange linkage exercised. manual-accounts posted an approved one-piece refund. |
| U11 | Recover the same sale after interrupted responses | manual-accounts truncated a successful response then reset the retry connection. After reload, status opened the original invoice with 22 available and account balance 1,300 MMK. |
| U12–13 | Preserve expense reversals and reconcile balances and reports | shipments showed 1,500.1234 reversed and compared dashboard net profit with the report. manual-accounts verified a balance correction to 1,110 after reload. TestFinanceIntegration and TestReportsIntegration ran. The owner's separate 150 MMK example remains pending. |

### Command results

13:00:49–13:03:30 Myanmar time, 21 December 2026. Expected zero exit status for each command and cleanup of the temporary project. All passed and Compose removed the test container and network.

| Command | Result |
|---|---|
| `make check` | PASS including 13 frontend tests, build, lint and Go checks |
| `make test-integration` | PASS. Two browser subtests skipped here by design and run in the next target. |
| `make test-e2e-production` | PASS 38 general and 4 account cases across Chromium and WebKit |
| `python3 -B scripts/ops/test_monitor.py` | PASS 3 tests |
| `make test-e2e` | SKIPPED. Used the compiled client for this rehearsal. |
| Owner session, actual printer and device checks | BLOCKED pending participation. No live OTP, hosted CI, staging deployment or production action attempted. |

### Phase 11 decision

On 21 December 2026 the owner confirmed UAT was all okay and requested Phase 12. This accepts the financial and operational workflows overall. No defects were reported. No per-case observations, physical printer details or exact owner build were provided. The rehearsal above identifies the locally tested source. Repeat affected checks against the staged artifact. No production authorization.

## Phase 12 final verification

21 December 2026, Myanmar time. Reviewed clean main `c156d15a663723a14827d8a8956d21740c564850`, v1.2.0. Documentation is the only change since 354dcda. Tests used the Phase 11 isolated verifier procedure on macOS with Colima and PostgreSQL 17. Both Vite modes used real Go and PostgreSQL with synthetic data and a mock mailbox. Recovery and restore used separate disposable disk-backed containers. Expected successful commands, exact reconciliations and rejection of invalid operations.

| Time | Command or inspection | Actual result |
|---|---|---|
| 13:05 | `make check`, `make test-integration` | PASS race suite, vet, lint, 13 frontend tests, build and database workflows. Browser subtests skipped by design in integration and run separately. |
| 13:05 | `bash scripts/ci/test-gates.sh` | First attempt exited 127, age tools absent. Installed the workflow's age and age-keygen v1.3.1 in a temporary bin directory. PASS invalid inputs, tamper rejection, encryption round trip and approval comparisons. |
| 13:05 | `pnpm --dir frontend audit --audit-level high`, backend `go mod verify` and `go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...` | PASS modules verified, no vulnerabilities reported by either scan. |
| 13:05–13:07 | `make test-e2e` | FAIL 37/38 general, 4/4 account cases. QA2 below. The verifier stopped before compiled preview. Restarted the remaining checks separately on fresh isolated PostgreSQL. |
| 13:06:01–13:06:22 | `python3 -B scripts/isolated/recovery.py` | PASS API kill, lost database, 12 s deadline rollback, recovery serialization, restart, replay, two cashiers competing for seven units, exact receipts and all 13 integrity checks. |
| 13:06:22–13:06:42 | `python3 -B scripts/isolated/restore.py` | PASS 82 table comparisons, 13 checks, 3.98 s recovery including verification and rejection of corrupt input and existing target. See [recovery record](backup-and-disaster-recovery.md). |
| 13:06 | Read-only GitHub branch, workflow, run and environment queries | HOLD. Active workflow, no listed runs, main reported unprotected and no environments configured. No dispatch or settings changes. |
| 13:07–13:10 | `make test-e2e-production`, `python3 -B scripts/ops/test_monitor.py` | PASS 38/38 general and 4/4 account cases in compiled preview including supplier staff access. PASS three monitor tests. |
| 13:08–13:09 | Backend `go test -race -count=5 -run "^Test(Authentication\|Permissions\|Distribution)Integration$" ./internal/authn ./internal/authz ./internal/pos` | PASS five repetitions in all three packages using a separate disposable PostgreSQL project. |
| 13:10:07–13:12:31 | `make test-e2e` full unchanged rerun | PASS 38 general and 4 account tests. Original failure retained above. |
| 13:12:33–13:12:48 | `python3 -B scripts/isolated/load.py` | PASS Phase 5 profile after browser cleanup. At 5/10/25/50 clients the runs lasted 0.38/0.66/1.50/4.02 s, 469.6/544.1/598.8/447.8 requests/s, mixed p95 26.1/49.0/76.4/222.3 ms. Zero errors in 3,240 measured calls. 371 synthetic sales, 14,840,000 MMK receipts, 9,637 remaining units and all 13 checks reconciled. |

### QA2 • new staff session • open

The first Chromium run reached frontend/tests/suppliers.spec.ts at the restricted staff sign-in. The Playwright trace showed a successful login response followed by two 401 responses from /auth/me with a cookie present. The browser returned to login. This is distinct from a supplier permission denial. The test uses the compatibility login in frontend/tests/session.ts. No bypass, retry configuration, timeout increase or assertion change was made. The supplier scenario subsequently passed in both modes.

database/queries/authentication.sql stamps sessions with clock_timestamp(). database/queries/authorization.sql checks creation against password change as well as expiry, revocation and active status. Timing is one possible explanation. A separate disposable PostgreSQL probe sampled clock_timestamp() 2,000 times with pg_sleep(0.01) and found no backwards steps. It did not observe the failed request. The original cause remains unresolved. On authorized staging reproduce immediate staff creation and login via OTP, observe sanitized session validity and clock ordering, verify revocation and repeat after restart. Never log cookies or OTPs.

### Limits

No fresh release packaging or container scans on the 98% full Docker disk. No promotion of the Phase 10 images. Reuse the Phase 10 local deployment evidence only for unchanged configuration. Target image testing, hosted gates, live OTP, real devices, migration of authorized representative data, offsite delivery, sustained load and external monitoring remain pending. See the [decision register](production-readiness-audit.md).
