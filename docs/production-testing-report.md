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
