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
