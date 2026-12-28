# Pwint Thit POS 1.2 handoff

## 27 December 2026 • Phase 5 staging final review

The owner confirmed successful staging POS access from a phone without VPN and verified Gmail OTP login using `shinpyaung4@gmail.com`. Phase 4 Owner Mobile Acceptance is CONFIRMED. No mobile login or OTP delivery test was repeated during Phase 5.

Phase 5 completed the final staging operations review. The staging override now uses the configured Resend API at `https://api.resend.com`. The backend uses the project web network for outbound HTTPS. The synthetic mailbox remains an isolated offline fixture on the private mail network and is not connected to the gateway. The gateway has no synthetic OTP route. The staging database owner record is `shinpyaung4@gmail.com`.

`make check` passed. The staging-only configuration guard, service health, Nginx syntax, loopback binding, anonymous 401/private no-store response, Resend TLS reachability, integrity checks, FIFO cost checks, stop/restart persistence, temporary PostgreSQL backup/restore and three monitor tests passed. Synthetic counts remained 2 users, 1 supplier, 1 purchase, 3 sales, 1 batch and 4 inventory movements. The staging stack, foreground connector and dedicated Colima VM are stopped. The named staging volume is retained. No production service, volume, database or business record was accessed.

Cloudflare Phase 3 and Phase 4 work remains complete. Phase 5 is complete with final status **PRIVATE STAGING VERIFIED**. Production remains NO-GO. See [Cloudflare staging progress](cloudflare-staging-progress.md), [test evidence](cloudflare-staging-test-report.md) and the [operations runbook](cloudflare-staging-runbook.md).

## 28 December 2026 • final security cleanup checkpoint

The staging VM, services and tunnel remain stopped. Local Nginx gateway credentials were rotated in the owner-only staging directory. This revokes the previous gateway hashes, while database-backed POS sessions were intentionally left untouched because the database was not started.

The Cloudflare tunnel runtime credential remains unchanged and is a pending remote account action. Do not reconnect the tunnel or replace that credential without explicit authorization.

The exposed full-access `Pwint Thit POS` Resend key was revoked after dashboard usage review. Two unused staging-named retry keys were also revoked. Resend currently has no verified sending domain, so no restricted replacement key was created. The revoked key was cleared from the private staging environment. Verify a sending domain, create a Sending access key restricted to that domain, and install it privately before publication. Bryce DNS reachability remains unresolved, and the temporary `api.resend.com` IP pinning remains documented for review.

The private staging OTP signing secret was rotated, invalidating pending OTP challenges. Existing database-backed POS sessions still need database-side revocation before publication. Database passwords and the Cloudflare tunnel runtime credential remain unchanged and pending rotation. Homebrew `age` and `age-keygen` v1.4.0 passed a disposable encrypted backup/restoration round-trip. The staging database restore was not repeated while services were stopped. Repository checks confirmed that environment and credential files are ignored and no secret-like files are tracked. The intended owner address is present in the staging seed and prior Phase 5 evidence. Synthetic test fixtures use separate addresses. No owner account was modified.

## November 3: original transfer batches, FIFO costs and sales analytics

Implemented the user's scope across database/API/tests/UI. Warehouse transfers preserve original product and batch identity and merge destination quantities into one inventory position per warehouse/batch. The user explicitly chose separate FIFO cost records behind that position. Migrations 000048–000052 seed current cost records, track their remaining quantities through immutable movement allocations, preserve historical arrival order, and use exact FIFO costs for sales, returns, damage/missing and warehouse valuation. Displayed landed unit/carton costs are remaining-stock averages for reference. Existing transferred stock and reservations are reclassified to original batches through audited adjustments; historical transfer-derived batches and invoices remain immutable.

Inventory → Stock status now offers Low Stock and Out of Stock, including active products never stocked. Low means positive available non-expired stock at or below the product minimum; Out means zero. Warehouse selection scopes the calculation. Reports → Best-selling Products includes sold/returned/net quantities and revenue, top-product charts and daily/hourly net revenue in Myanmar time with existing date-range presets/custom filters. Its API requires reports.view plus sales.view and exposes no costs or profit. See [implementation and verification](warehouse-fifo-and-sales-analytics.md).

`make check`, the full PostgreSQL integration suite and all 40 production-bundle Chromium/WebKit tests passed. Migrations through 000052 and the updated API/frontend are deployed at http://localhost:8088; all services are healthy, nginx syntax is valid, and the new APIs reject anonymous requests. Final live checks again confirmed unchanged quantities, reservations and valuation, with no missing FIFO arrival dates. Regression coverage includes upgrading legacy transferred/reserved stock, unchanged batch counts, mixed-unit sales spanning different cost records, original-cost refunds, exact missing-stock losses, cost immutability, filters and Myanmar reporting boundaries. Existing-data migration was rehearsed in an isolated restored copy before deployment. Stock totals and valuation were preserved: 1,705 sellable, 506 reserved, zero damaged, 105,318,766.6667 MMK sellable value. All five existing integrity checks and four new cost-layer checks returned zero discrepancies. A private backup is retained outside Git; no real sales/payments were posted during verification. Wait for the user's next scope.

## November 1: clean numeric field display

Prices, amounts and quantities now hide insignificant trailing decimal zeros in resting fields, including loaded purchases, shipping/receiving, stock and payment forms. Meaningful fractions and exact submitted strings are retained; exchange-rate inputs explicitly preserve decimal precision. Typed decimal text remains stable until blur and focus does not rewrite the field. See [number display](number-display.md).

`make check` passed (13 frontend unit tests), followed by all 40 real-stack production-bundle Chromium/WebKit cases. Browser assertions cover unpadded loaded values, fractional quantities, large exact numbers, and unchanged saved financial/stock results. No schema or business data changes. Only the frontend is deployed at localhost:8088. Wait for the user’s next scope.

## October 31: transferred manual-stock correction and damaged-sale payments

Fixed correction eligibility for manually entered stock after one or more warehouse transfers. Migration 000047 follows immutable source-batch ancestry; inventory shows Correct landed cost for eligible transfer descendants while retaining Super Admin enforcement and purchase-origin restrictions. Enter the complete corrected landed cost including cargo. Original batches, completed sales, transfer snapshots and other warehouse stock remain unchanged.

Reduced-price damaged sales now offer Cash or Bank transfer, a matching receiving account and an optional bank reference. The form explains that a paid sale needs an account to record the received money; Record issue requires no payment account. Existing below-cost approval and atomic stock/payment controls remain intact.

`make check` passed (13 frontend unit tests), full PostgreSQL integration passed, and all 40 production-bundle Chromium/WebKit cases passed. Regressions cover two transfer legs with cargo, correction without changing historical invoice profit, future FIFO costs, and bank damaged-sale ledger entries. Migrations/API/frontend deployed at http://localhost:8088 with healthy services and valid nginx configuration. All five existing-data integrity checks returned zero before and after deployment. Read-only verification confirms Malkist Large BAT-2026-0001 / TRF-2026-0002 at Mandalay Warehouser is eligible, with 1199 pieces and no reservations. No real stock costs or payments were changed. Wait for the user's next scope.

## October 31: correct landed cost for manual stock

Super Admin can use **Inventory → Correct landed cost** on batches created by Add existing stock, including expanded grouped inventory. Enter corrected cost per base unit and a reason. Migration 000046 creates a new finalized manual batch for the remaining sellable/damaged quantities, moves stock through paired dated adjustments and records immutable correction/audit history. Original batches, sales/profit, refunds and movements remain unchanged. Receiving date, expiry, carton size and warehouse selling prices are preserved. Reserved stock must be released; fully depleted and non-manual batches cannot be corrected through this action. See [manual stock cost corrections](manual-stock-cost-corrections.md).

Backend/API and SQL enforce active Super Admin. Product/stock locks, stock versions and immutable request identities protect against concurrent changes, stale edits and duplicates. The full PostgreSQL integration suite passed with rollback/concurrency/permissions regressions. `make check` passed (13 frontend unit tests), and all 40 real-stack production-bundle Chromium/WebKit cases passed, including correcting stock after a sale/refund while retaining historical profit and using corrected cost in future FIFO quotes.

Migration 000046 and the updated API/frontend are deployed at http://localhost:8088; all services healthy. Nginx syntax, anonymous correction API rejection and database connectivity verified. All five existing-data integrity checks returned zero before and after deployment. No real stock costs were changed during verification. Wait for the user's next scope.

## October 31: carton/piece warehouse dispatch

Goods to dispatch now offers Carton or the product's individual stock unit, with loose-unit entry alongside cartons. Available quantities and the dispatch preview show cartons plus loose units and the base-unit total. Switching modes preserves the exact quantity. Conversion uses each source batch's recorded carton size; batches without one explain the base-unit-only choice. Exact fixed-point validation rejects invalid precision, overflow and over-dispatch. Existing transactional API movements, version checks, retry handling and receiving/costing remain unchanged; no schema changes. See [warehouse transfer packaging](warehouse-transfer-packaging.md).

`make check` passed with 13 frontend unit tests, and all 40 production-bundle Chrome/Safari cases passed. The expanded transfer workflow checks mode switching, cartons plus loose units, stock limits, mobile layout, source deductions and destination landed costs. A scoped fieldset width fix resolves mobile overflow. Only the frontend was deployed at http://localhost:8088; nginx syntax, served bundle and API/database health were verified. Existing business data was not modified. Wait for the user's next scope.

## October 31: automatic photo compression and compact logo

Fixed the user's large-photo upload rejection by processing JPEG/PNG files in the product form before uploading. Source files up to 50 MiB are resized proportionally to a maximum 2048-pixel side and compressed toward 1 MiB, retaining PNG transparency and browser-decoded orientation. Additional resizing handles noisy images that remain too large. Save is disabled during processing; processing failures retain the previous selection, and temporary URLs are released. Reload product is now offered only for conflict responses. Existing API/storage validation and business data remain unchanged.

Reduced the sidebar logo from 192 to 128 pixels maximum width, with a 64-pixel frame instead of 96 pixels. `make check` passed (Go race/vet, lint, 11 frontend unit tests, TypeScript and production build), and all 40 real-stack Chromium/WebKit browser cases passed. Regressions upload a 5000×3000 image with a file size above 2 MiB and a noisy PNG above 2 MiB, checking saved dimensions/size and replacement. The smaller logo was visually inspected. Only the frontend was rebuilt/deployed at http://localhost:8088; nginx syntax, served bundle and API/database health were verified. No migration or business-record changes.

## October 30: direct product images and official logo

Implemented and deployed the user's direct-file upload correction: no Supabase and no image URL entry. Product forms support JPEG/PNG selection, preview, replacement and removal. Migration 000045 stores validated image bytes in PostgreSQL, with atomic product/version/audit writes and permission-protected image reads. Catalog rows, grouped variants, details, POS search and cart display photos. The supplied transparent logo appears in the desktop sidebar and mobile drawer. See [product images](product-images.md) for limits and implementation details.

`make check` passed with 11 frontend unit tests; the full PostgreSQL integration suite and all 40 production-bundle Chromium/WebKit cases passed. Image tests cover persistence, stale edits, rollback, removal and cashier permissions. Test fixtures now isolate image logins, and navigation assertions account for browser scroll clamping. Frontend/API/PostgreSQL are healthy at http://localhost:8088; migration, nginx syntax, logo serving and anonymous-image rejection were verified. All five existing-data integrity checks returned zero before and after deployment. Existing business records and database volume were preserved. No financial/inventory rules changed. Wait for the user's next scope.

## October 30: six-phase UI/UX redesign

All six phases from the user's redesign brief are complete, verified and deployed at http://localhost:8088. See [the release review](ui-redesign/release.md) and [phase evidence](ui-redesign/progress.md). The light-only red/yellow system now has compact shared controls, a PT shell, redesigned operational/financial layouts, account rows, labelled payment balances and accessible real-data charts. No production API contracts, permissions, financial logic, schema or business records changed.

`make check`, the full PostgreSQL integration suite and all 38 Chromium/WebKit cases against compiled production bundles passed. `make test-e2e-production` is now available; browser workers are capped at four to match authentication hash capacity. Fixtures use database timestamps where strict current-time checks require them. Existing-database integrity checks reported zero violations in all five categories. Frontend/API/PostgreSQL are healthy; only the frontend container was replaced. Nginx and live Chrome login/mobile/API smoke checks passed.

Charts preserve exact decimal values and disclose current-page scope; historical trend series remain unavailable from the current API. Public deployment prerequisites from the earlier production review still apply. All six phase commits are pushed. Wait for the user's next scope before adding another module or redesign.

## October 27: production-readiness review

Deployment completed October 29 after resuming the interrupted build session. The already-built isolated release is running at http://localhost:8088; frontend, API and PostgreSQL are healthy and migration execution succeeded. Nginx syntax, login HTTP 200, no-cache and security headers were verified. All five read-only integrity checks again returned zero violations. Existing data/volume and unrelated workspace UI edits were preserved. Review code was committed and pushed as `0bdec4f`.

See [the review report](code-review-2026-10-27.md) for findings, verification and remaining deployment requirements. Fixed uncertain checkout handling when a committed success response is truncated, Headers-object merging, and POS rendering of large exact totals. Added six frontend unit regressions to `make check` and extended the real-stack Chrome/WebKit account workflow to verify a committed checkout retry has exactly one stock and cash effect. All checks, PostgreSQL integration, and 38 browser cases passed.

Updated Go to 1.27.3, backend security dependencies, Vite to 8.3.3 and source-map-js to 1.2.2; pnpm remains 12.3.4. Frontend audit is clean; govulncheck reports no affected imported packages (an unused OpenPGP package has a module-only advisory). API requests now bound database work to 12 seconds. Nginx blocks frame embedding and object content. No financial rules or schema changes were made.

The read-only `scripts/verify-integrity.sql` reported zero violations for movement/stock reconciliation, sale FIFO quantities, invoice totals, and historical cash/personal-debt balances in the existing database. No business records were changed. Existing unrelated frontend visual edits remain separate; only the POS import and exact-total expression belong to this review. Public production readiness still depends on HTTPS, least-privilege database deployment, verified backups/restores, monitoring and representative load testing.

## October 21: permanent bank/cash account deletion

User explicitly authorized deleting accounts and their transaction history. Migration 000044 and Super Admin-only DELETE /accounts/:id implement this exception to archival/append-only rules. The UI previews balances/counts, requires the exact account name and a reason, and rejects stale confirmations. Deletion removes the account, account metadata changes, ledger entries, linked payments/allocations and personal transactions atomically. Source purchases/sales/expenses/returns, stock movements, costing snapshots and security audits remain; outstanding balances and payment reports recompute from remaining settlements. Linked reversals are included; cross-account linked reversals or remaining negative creditor balances block deletion instead of erasing unrelated accounts. Audit receipts and request-ID tombstones prevent retries recreating erased transactions. No live business accounts were erased during implementation. See [permanent account deletion](account-deletion.md).

## October 21: bank/cash categories and integrated personal accounts

The user's payment/account improvement scope is implemented in migration 000043 and the account/payment UI. Accounts & balances contains Bank Accounts, Cash Accounts, Other People's Accounts and legacy accounts needing classification. Setup records bank/holder/number or cash name/owner with an atomic opening-balance ledger entry. Account cards show bank prominently and holder beneath, with explicit Archive Account and Restore Account actions. Manual account transactions use a date only with automatic time.

Supplier payments start with Bank Transfer or Cash and one paying account selection, filtered to matching business accounts plus people paying on the business's behalf. Cash asks who received it; that recipient is snapshotted in ledger and supplier history. Free-text bank details are removed. Other payment selectors filter by method, and the database rejects category mismatches. Existing payment methods/history remain intact.

Other People's Accounts integrates borrowing, lending, gifts received/given, partial/full personal-loan collections, creditor repayments and corrections. Lending and borrowing are distinct ledger sides; gifts move actual cash with zero debt. Customer invoice receivables remain separate. Corrections preserve original cash/debt entries and add offsets. `/creditors` remains only a compatibility bookmark to the integrated category; its sidebar and Payment centre entries are removed.

Verified full PostgreSQL integration, `make check`, and all 38 real-stack Chromium/WebKit cases in the isolated release. Backend coverage includes separate debts, gifts, overcollection/overdraft rejection, retries, audit rollback, partial/full settlement, reversals and archival. One browser attempt was invalidated by refreshing its release files mid-run; the subsequent stable run passed. See [account-categories-and-people.md](account-categories-and-people.md).

Migration 000043 completed successfully; API, frontend and PostgreSQL are healthy at http://localhost:8088. Live Safari confirms the cash-account/recipient flow without bank details and removal of the separate Owed Money sidebar entry. No real payments were posted during verification.

Unrelated visual changes remain in the workspace. The POS file also contains unrelated edits: only the `AccountSelect` method prop belongs to this phase; the release and Git index use the tracked baseline plus that focused change.

## October 20: unified account payments and third-party liabilities

The user requested POS, customer collections, supplier/transport/expense payments and creditor repayments integrated with Accounts & balances. Migration 000042 extends the immutable account ledger to support separate creditor liabilities. New money payments require an explicit business account or eligible third-party creditor; account/creditor row locks prevent concurrent and backdated overspending/overrepayment. Historical entries, exchange rates and existing balances are preserved; legacy unassigned source corrections remain unassigned.

**Money owed to others** is available in Finance and Payment centre. Create creditors, select third-party funding for supplier/transport/paid operating expenses, inspect funding/repayment history, make partial/full repayments from selected accounts, and reverse mistaken repayments with immutable offsets. Customer receivables remain separate. Account history now includes payer/payee, method and reference. See [unified-financial-ledger.md](unified-financial-ledger.md) for operating rules and migration behavior.

Verified `make check`, full PostgreSQL integration and all 38 real-stack Chromium/WebKit tests against isolated release source. Coverage includes concurrent debit rejection, no-account/insufficient-funds rejection, duplicate prevention, audit rollback, historical supplier conversion, third-party cargo funding, partial/full customer collection cash entries, partial/full creditor repayments, funding corrections and repayment reversals. Earlier browser attempts hit canceled dashboard fetches during navigation; the final isolated rerun passed all cases. The isolated copy uses its own dependencies to avoid Vite rejecting font paths outside its root.

Migration 000042 completed successfully and the verified build is deployed at http://localhost:8088; API, frontend and PostgreSQL are healthy. Deployment was built from tracked baseline plus only this feature's changes. Unrelated preexisting visual edits remain in the workspace and must not be included in this feature's commit or deployed accidentally. Tests use disposable databases; no real transactions were created by verification.

## October 20: account management and transaction date/time

Follow-up: the user requested no time input in Update actual balance. Balance adjustments now show the date only and use the automatically captured form-open time; other manual transactions keep editable date/time. Existing ledger/reconciliation rules remain unchanged. `make check` and all 36 real-stack browser tests passed on rerun after an interrupted run timed out. Only the focused frontend change was built for deployment.

Accounts now has Manage account for name/bank/reference edits and Active account for archive/restore. Archival replaces destructive deletion, preserves balances/history in the screen and total, and excludes accounts from new-payment options. New manual/payment entries into archived accounts are rejected; source-linked expense reversals still correct their original account. Migration 000041 adds metadata versions, immutable retry records, identity/deletion guards and the active-account entry guard. PATCH requires accounts.manage; edits, audit and retry records are atomic, and stale versions cannot overwrite newer edits.

Manual transaction forms use separate Myanmar date and time fields with seconds and explicit UTC+06:30 serialization, required values and an active-account default. Existing future-date and reconciliation restrictions remain unchanged.

Verified `make check`, PostgreSQL integration and all 36 real-stack Chrome/Safari browser tests. Regressions cover chosen date/time persistence, metadata editing, archive/restore, permission denial, request retries, stale/concurrent updates, audit rollback, archived payment rejection and source reversals. Migration and deployment succeeded; all services are healthy. Live Safari shows Manage account and the new date/time controls. Deployment used isolated source to exclude unrelated uncommitted visual changes; no real ledger data was modified during verification.

## October 20: Finance sidebar cache fix

Safari had cached older HTML separately for `/assistant`, `/expenses` and `/finance/profit`, loading an older bundle without Accounts & balances. Reloading restored the link. Nginx now requires revalidation of `index.html`, including SPA route fallbacks, so subsequent deployments cannot silently reuse stale app shells. Existing previously cached pages need one reload.

Added browser regression coverage for clicking all four Finance destinations and retaining the Finance links and sidebar position. `make check` and all 36 real-stack Chromium/WebKit cases passed. Live nginx syntax and all four Finance route cache headers were verified. Deployed only the nginx configuration over the existing frontend image to preserve unrelated uncommitted UI work; database and business records were untouched.

Follow-up: the same preexisting Safari cache affected other pages. Refreshed all sidebar destinations and home in the user's Safari session and confirmed Accounts & balances remained present. Verified revalidation headers on all 28 sidebar routes and expanded the browser regression to assert the Accounts link on every destination. Fresh `make check` and all 36 real-stack browser tests passed.

## Current scope and baseline

The user supplied the v1.2 redesign scope: one resumable purchase workflow through shipment/transportation/costing/receiving/inventory, optional sections controlled by checkboxes, full Super Admin permissions with explicit accounting/security restrictions, and automatically generated readable business IDs. This scope has been implemented on top of the verified v1.1 baseline. Do not start another business module without new user scope.

- Local app: http://localhost:8088, Docker Compose with the existing PostgreSQL volume.
- Branch: `main`; frontend version: `1.2.0`. Use pnpm and retain the pinned packageManager/lockfile.
- Read `AGENTS.md`, the system specification (including section 70), and `docs/releases/v1.2.md`.
- Light-only appearance remains the preference. Preserve real records, exact amounts, historical rates, batch costs, ledger-based payment statuses, immutable stock movements and finalized costing.

## Implemented behavior

- `/purchases/:id` is the daily workflow workspace. Progress comes from purchase-item allocations, shipment states, finalized costs and posted receipts. All quantities must be allocated and every active linked shipment received before completion.
- Arrange shipment preloads the purchase's remaining goods; partial and consolidated shipments still work. Warehouse creation/edit/archive, shipment editing, transport stages, optional shipment expenses, transit/arrival, landed-cost confirmation and receiving happen in the same workspace.
- Receive Goods uses a wide desktop dialog with responsive product cards, separate quantity/batch sections and prominent received/missing/sellable totals. Other edit dialogs retain their compact size.
- Shipment and goods-receipt lists remain available for record history. Original purchase details and financial history expand within the purchase.
- Optional product/supplier/purchase/shipment/transport sections use checkboxes. Collapsing retains existing values rather than silently discarding costs.
- Normal creation forms no longer request product/supplier/purchase/shipment/receipt IDs. All requested IDs have readable type/year sequences, with UUIDs retained internally. Added sales-order/transportation/adjustment/damage/loss references also cover existing rows; preexisting identity columns remain unchanged.
- Server-side Super Admin grants already include all registered permissions. Added open-shipment editing, audited unpaid-stage removal, warehouse editing/archive, and controlled purchase reversals. Paid stages, finalized costs, posted counts/rates and stock/audit history retain intentional restrictions. See the release-note control matrix.
- A purchase can be reversed only without active shipment, payment allocation or supplier return activity. It preserves original amounts/items and records an immutable dated reversal event. Historical payables retain it before that date; purchase/currency reports include equal opposite reversal activity on the reversal date.

## Verification

- `make check` passed: Go race tests/vet, frontend lint and production build.
- `make test-integration` passed against PostgreSQL, including concurrent IDs, transactional counter rollback, import collision reservation, retry-stable IDs, immutable reversals and historical report offsets.
- `make test-e2e` passed: 25 browser tests, with Chromium/WebKit regressions and a new same-purchase-URL workflow through receiving, inventory confirmation, reload, mobile layout and denied staff mutations.
- Tests use disposable databases/accounts; they never seed or reset real app data.
- `make up` rebuilds the running app and applies additive migrations. Git push alone does not update the local app. Never remove database volumes.

## Relevant files

- Database migrations: `000023_workflow_ids.sql`, `000024_purchase_controls.sql`.
- Linked workflow/management queries: `database/queries/workflow.sql`; corresponding generated Go stays committed.
- Purchase workspace: `frontend/src/pages/purchases/PurchaseWorkflow.tsx`.
- Reused inline forms: shipment details/actions/create, goods receiving.
- Reversal report preservation: purchasing backend integration and report purchase/currency/payables queries.
- User guide: `docs/user-guide.md` and `frontend/src/pages/help/guide.ts`.

User authorized committing and pushing verified completed phases to origin. Keep secrets, credentials, local backups, build output and browser artifacts out of Git.

## Packaging, shipments and supplier payments follow-up

The user supplied `Pwint_Thit_POS_Packaging_Shipment_Payment_Requirements.md`. See `docs/packaging-shipment-payments.md` for the implementation review and business decisions. The user explicitly confirmed supplier invoice debts and transport-provider debts must remain separate.

- Product forms expose purchase packaging, per-product contents, reference purchase prices in MMK and independent retail/wholesale prices for each unit. Purchase defaults and reference cost previews never replace historical purchases or landed batch costs.
- Purchase workspace includes package allocation totals; shipment entry can accept package counts. Existing split/consolidated shipment and multi-leg costing integrity is retained.
- POS supports carton and bottle lines together, reserving quoted FIFO quantities across lines.
- `/supplier-payments` and purchase details provide partial/full supplier payments, histories, method setup, filtering and balances. Transactions serialize against the purchase and deduplicate retries; payment, allocation and audit writes commit together. Payments currently settle in the purchase currency at its historical rate. No supplier advance or cross-currency settlement feature is implied.
- Additive migrations 000025–000028; sqlc-generated query files are committed. Existing financial/stock data is preserved.
- Verification includes `make check`, PostgreSQL integration tests (concurrent overpayment, retry deduplication, audit-failure rollback, immutable payment history, independent prices and mixed-unit FIFO), and 26 real-stack Chromium/WebKit browser tests. The browser suite covers 80 cartons × 16 bottles, two 40-carton shipments, rejected excess allocation, partial/full payments and completed mixed-unit sales.

Wait for the next user scope before adding another module. The v1.2 controls above continue to apply.

## October 6 continuation verification

Re-reviewed the original packaging/shipment/payment requirements after the interrupted session. The implementation was already in local commit `0ebc0a4`; no duplicate feature implementation was needed. Requirement coverage and accounting boundaries are recorded in `docs/packaging-shipment-payments.md`.

Fresh verification passed: `make check`, `make test-integration`, and all 26 real-stack browser tests from `make test-e2e`. Started the existing Colima runtime and rebuilt/started the local app with `make up`; migration exited successfully and PostgreSQL, backend and frontend are healthy at http://localhost:8088. Existing database volume was preserved. Initial test attempts were blocked by a stopped runtime and sandbox network access; the authorized reruns passed.

## October 7: central payments, warehouse pricing and delivery follow-up

The user's six-part scope is implemented. See `docs/distribution-payments-warehouse-pricing.md` for business rules and screen locations.

- Product creation explains that packaging defines future purchase/sale units and does not create stock. Existing packaging is retained.
- `/payments` centrally manages supplier payments, customer invoice collections, cargo-terminal payments and separate shipment-cost settlements. Categories and mutations enforce existing backend permissions. Cargo payments use the immutable ledger, historical rates, request deduplication, shipment locking and atomic payment/allocation/audit transactions. Cancelled shipment charges remain visible with their status; cancellation does not erase financial history.
- `/warehouse-prices` and POS's Prices button configure independent retail/wholesale prices for each warehouse/product/unit, including cartons and individual units. Priority: customer special price, warehouse price, product default. Existing invoices and batch costs are unchanged.
- Stock issue entry accepts configured cartons or individual units, previews affected stock, and converts on the server before immutable movement posting. Mixed-unit FIFO sales remain supported.
- Shipment creation/edit records cargo-terminal delivery or collection. POS records customer collection or delivery by us. An optional checkbox enables person/vehicle details. Saved details appear in shipment summaries and invoice snapshots. Missing fulfillment details display as unspecified. Migration 000031 preserves the installed migration checksums and existing recorded values, including delivery defaults previously assigned by migration 000029; it removes that database default for subsequent records.
- Migrations 000029–000031 are additive; generated sqlc bindings are included. No real business records are seeded, reset or converted by tests.
- Verification: `make check`, PostgreSQL integration tests and all 26 real-stack Chromium/WebKit tests pass. Added coverage includes warehouse price validation, exact package damage, delivery persistence, central customer collections, cargo partial payment/history, concurrent overpayment protection, audit-failure rollback, foreign-currency cost settlement, cancelled-charge history and permissions.

Wait for the user's next scope before starting another module.

### Local deployment recovery

The local database already recorded migrations 000029 and 000030 from October 6. Restored 000029 to its exact installed checksum and added 000031 to make missing shipment fulfillment nullable without changing any existing fulfillment values. Never bypass migration checksums or rewrite schema_migrations. `make up` succeeded; the frontend, backend and PostgreSQL are healthy, and http://localhost:8088/api/v1/health reports the database connected. The existing database volume was preserved. PostgreSQL integration tests and all 26 real-stack Chromium/WebKit browser tests were rerun successfully with the full migration chain.

## Landed-cost selling-price workflow

The current user scope replaces price entry during product creation with pricing after landed-cost finalization. Product create/edit forms now define packaging without price inputs; existing saved reference/default prices are preserved for compatibility.

- Warehouse prices and the POS Prices action select a finalized shipment item for that warehouse/product. Purchase, allocated cargo, additional and landed costs display per selected packaging unit and base unit. Costs use the immutable MMK allocations and confirmed sellable quantity; the latest finalized reference is initially selected, with older references available explicitly.
- Enter an individual bottle/piece price or a nonnegative markup on landed cost, separately for retail and wholesale. Both the selected package and base-unit prices save together. Base prices round to four decimal places; package prices multiply that rounded base price by contents. Other warehouses and other packaging units stay unchanged. A 220,000 MMK purchase plus 20,000 MMK cargo per 12-bottle carton yields 240,000/carton and 20,000/bottle; a 5% markup yields 21,000/bottle and 252,000/carton.
- Additive migration 000032 defines finalized cost references and an atomic pricing function. `/pos/pricing-costs` and `/pos/landed-prices` require product update, purchase-cost viewing and landed-cost viewing permissions. Saving revalidates product version, warehouse, packaging and finalized cost source on the server, with exact numeric calculations and atomic price/version/audit writes. Audit records retain the cost source and both saved prices. Existing cost snapshots, batch values, customer special prices and invoice history are preserved.
- No finalized source (including a zero-sellable shipment) means the new pricing form cannot save. Legacy default-price APIs remain compatible with existing callers; the new normal UI uses the landed-cost workflow.

Verification: `make check`, `make test-integration`, and all 28 real-stack Chromium/WebKit browser tests passed. Coverage includes the exact 220,000 + 20,000 MMK / 12-bottle example, direct price and percentage markup, two warehouses with different cargo costs, reload persistence, mobile layout, missing finalized costs, permission denial, stale version rejection and atomic rollback on audit failure. Initial browser test fixtures were corrected to supply shipment dates and expect finalization's 201 status; one existing Safari scroll-tolerance boundary failure passed on the full rerun without changing that test. Mobile pricing screenshot was visually reviewed. Wait for the user's next scope before another module.

Deployment: `make up` succeeded with migration 000032; PostgreSQL, backend and frontend are healthy at http://localhost:8088. Existing database volumes were preserved.

## Transportation fee basis follow-up

The user requested total-shipment or per-carton transportation fees. Add/edit stage now selects the basis, shows a live exact total, and keeps loading/unloading/other charges separate. Per-carton billing stores rate and positive billed count (up to six decimal places); PostgreSQL computes and rounds the transport total to four decimal places. Client-supplied totals cannot override per-carton calculation. The timeline displays the saved rate × count.

Migration 000033 preserves existing amounts by defaulting older stages to TOTAL without rewriting rows. A carton suggestion uses historical purchase carton conversions where available, otherwise configured product carton conversions; if any shipment line has no carton conversion, no partial/invented count is shown. Billed count is confirmed/editable because cargo packaging may differ. Rate and count are saved snapshots, never recomputed when product packaging changes. New fields follow existing cost-view permissions. Existing transaction, version, paid-stage and finalized-cost controls apply. SQL-generated Go bindings are regenerated.

Verification: `make check`, `make test-integration`, and all 28 real-stack Chrome/Safari tests passed. Coverage includes exact fractional carton rates/counts, ignoring client totals in per-carton mode, invalid counts/bases, switching back to total mode, permission filtering, audit rollback, carton suggestions, reload/edit persistence, and unchanged downstream landed-cost totals. The existing authentication test's Users & access link was scoped to the Administration navigation region to avoid ambiguity with the home-page shortcut. `make up` applied migration 000033 successfully; the local app and database are healthy. Existing business records and database volumes were preserved. Wait for the next user scope.

## Arrival-based sellable quantities follow-up

The user requested sellable quantity only after arrival, derived from received minus damaged. Before arrival, shipment costing previews use expected quantities only and expose no received/damaged inputs. After ARRIVED, the form requires actual received and damaged base-unit counts, displays calculated sellable quantity, and sends the counts for server-side exact validation/subtraction. Finalization remains atomic and permission enforced; normalized counts participate in the preview token and immutable costing document. New columns retain the confirmed arrival counts on shipment items with database consistency and arrival-state guards (migration 000034).

Goods receiving prefills those counts and requires exact received/damaged reconciliation for new finalizations, including rejecting different received/damaged counts that happen to produce the same sellable total. Legacy finalized shipments have null arrival-count fields and retain the previous sellable-total reconciliation, with no invented historical counts or snapshot rewrites. Existing batch costs, receipts, rates and movements remain unchanged.

Verification: `make check`, `make test-integration`, and all 28 real-stack Chrome/Safari browser tests passed. Tests cover rejection of pre-arrival actual counts, expected-only planning, server-derived sellable quantity, invalid/damaged/zero/fractional counts, receipt reconciliation, prefills, and the full 55 received − 5 damaged = 50 sellable workflow through inventory and pricing. `make up` completed with migration 000034; frontend, backend and PostgreSQL are healthy, and the local health endpoint reports a connected database. Existing database volumes were preserved. A final check was initially blocked by an approval-review usage limit, then reran successfully when the user resumed. Wait for the next user scope.

## Shipment cartons and pieces display

The user requested carton and piece quantities during shipment creation. Purchase-option and purchase-workflow queries now include the base unit and carton size, preferring the historical carton purchase conversion and otherwise using configured product CARTON packaging. CreateShipment displays both Available and In this shipment as cartons plus loose units, with total individual units in parentheses. Updates follow either base-unit or purchase-package input. Missing carton conversion remains explicitly unknown; no counts are invented. All calculations use fixed-point integers and do not alter stock/allocation writes. Generated SQL bindings are included; no migration is needed.

Verification: `make check`, `make test-integration`, and all 28 real-stack Chrome/Safari tests passed. Browser coverage verifies 40 cartons / 640 bottles in the purchase workspace and 5 cartons + 1 bottle / 61 bottles in standalone shipment creation. The mobile shipment form screenshot was visually reviewed. Wait for the next user scope.

Deployment: `make up` completed successfully; frontend, backend and PostgreSQL are healthy at http://localhost:8088. Existing database records and volumes were preserved.

## Package-based cargo fees and expected quantity

The latest scope replaces carton-specific/total-basis form controls with Package Type, Package Quantity, Fee per Package (MMK), and calculated Total Cargo Fee. Types come from shipment product packaging, including historical purchase conversions. The suggested count is the sum of expected stock divided by the selected conversion, only when every line supports that type; users confirm the cargo bill's actual count. New stages always start with a unit rate. PostgreSQL calculates rate × count exactly, stores both inputs, ignores client totals, and retains separate additional costs. Migration 000035 adds PER_PACKAGE alongside legacy modes without rewriting old rows. Existing total-only stages show their saved amount and require an explicit package rate/count to replace it. Paid/finalized protections, permissions, transactions and audit history remain enforced.

Expected Base Quantity and both shipment-creation entry points display packages with equivalent base-unit counts (including loose pieces). Historical purchase packages take priority; otherwise the largest configured package is displayed. No inventory quantities are changed by these display calculations.

Verification: `make check`, `make test-integration`, and all 28 real-stack Chrome/Safari browser tests passed. Coverage includes 20,000 × 5 = 100,000, PACK billing, fractional quantities and exact rounding, ignoring spoofed totals, invalid counts/types, package rate persistence/editing, cost permission filtering, shipment display and unchanged downstream landed costs. An unrelated supplier pagination dropdown timed out on the first browser run; the full rerun passed. The integration audit-count expectation includes the two new package update assertions.

Deployment: `make up` applied migration 000035 successfully. Frontend, backend and PostgreSQL are healthy; the local health endpoint reports a connected database at http://localhost:8088. Existing records and database volumes were preserved. Wait for the next user scope.

## October 8 scope: warehouse stops and optional POS credit

The user requested multiple warehouse stops/destinations, receiving and selling at an intermediate warehouse, warehouse-to-warehouse movements, and optional credit in POS. They confirmed both full receipt at an intermediate warehouse and splitting goods between intermediate/final warehouses must be possible.

POS implementation: unchecked Sell on Credit checkbox; immediate sales require full payment; credit exposes due date, supports zero/partial payment, and retains customer/credit-limit rules. Blank tender means exact payment normally and zero on credit. Migration 000036 enforces opt-in in the shared server quote/checkout function and snapshots the choice. The nullable Go field preserves legacy request payloads for replay; omitted consent is false for new sales. Existing invoices are unchanged.

Warehouse work is not implemented yet. Current schema has one finalized costing and one posted receipt per shipment, with its single destination determining the receipt warehouse. Multi-stop work must introduce separate per-stop quantity and costing reconciliation, prevent duplicate availability, and preserve existing immutable batch costs, financial allocations and audit history. A warehouse transfer must remove available stock at dispatch and add it only on destination receipt. The user has been asked whether new cargo on A→B transfers increases landed cost at B or is a separate transport expense; that decision is pending. Do not silently choose a financial treatment or claim the warehouse scope is complete.

POS verification: `make check`, `make test-integration`, and all 28 real-stack Chromium/WebKit browser tests passed. Tests cover rejection of unpaid immediate sales in both quote and checkout, checkbox default/toggling, hidden due date, explicit partial-credit checkout and the resulting customer ledger. Existing cash sales, credit limits, below-cost approvals and rollback tests pass.

POS deployment: `make up` applied migration 000036 successfully; local frontend/backend/PostgreSQL are healthy and the API reports a connected database. Existing records and volumes were preserved. Multi-warehouse implementation remains pending the transfer-cost clarification above.

## October 8: warehouse legs, Business data and AI demo

This supersedes the earlier pending multi-stop scope: the user chose separate warehouse-to-warehouse shipments, each with one source and destination. Partial or full dispatch supports A → B, selling at B, and a later B → C shipment. The user explicitly chose increasing destination landed cost with the new cargo fee, and approved a sample-response chatbot demo before providing an API.

Migration 000037 links stock_transfers to normal shipments for existing cargo stages, expenses and central payment allocations. Dispatch atomically snapshots source cost, removes source availability with immutable movements, and records the request/audit; retries deduplicate. Receipt locks the shipment, validates every received/damaged count, cumulatively allocates cargo/additional MMK costs by dispatched base quantity, creates new immutable destination batches, adds destination movements, and records costing/audit atomically. Original batch costs and expiry stay preserved. Source purchase lineage is recursively retained for supplier returns. New destination costs participate in warehouse pricing and FIFO POS. Controlled cancellation requires all goods physically returned, restores source stock once through reversal movements, and retains recorded cargo debts. Generic shipment status/destination/cost edits cannot bypass transfer controls. Terminal transfer items and finalized batch costs are immutable.

UI: `/transfers/new` is linked from Purchasing and Create shipment. `/shipments/:id` recognizes warehouse legs and shows batch quantities, source/destination costs when permitted, cargo stages, expenses, receipt and return-to-source controls. Stock, batch history, shipment, damage/missing and movement reports include derived destination batches. `/business-data` presents sales, stock and payment reports with existing date/pagination controls. Inventory adds separate inbound/outbound sellable quantities; payment ledger is the 15th report with backend permissions and historical currency/date handling. `/assistant` is an explicitly labelled sample-response demo: no provider, secret, external calls, real-data processing or persisted chat yet. Real AI integration remains future scope once a provider is supplied.

Verification: `make test-integration` passed, including concurrent dispatch exclusion, retry deduplication, stock unavailable before receipt, source-cost preservation, destination cargo capitalization, receipt/audit rollback, exactly-once return reversals, terminal immutability, purchase lineage and historical payment date boundaries. All 30 Chromium/WebKit real-stack browser tests passed, including 100 → 110 MMK destination unit cost, stock at both warehouses, FIFO sale costing, Business data columns and the labelled chatbot demo. The first new browser run exposed a missing confirmation note in its source-stock fixture, corrected before the passing full rerun. The demo mobile screenshot was visually reviewed. Original POS credit changes remain intact.

Final verification also passed `make check` (Go race/vet, frontend lint/build) and the full 30-test browser suite after adding live sellable/missing quantities to the receipt form. The chosen shipment model is separate warehouse legs, not multiple destinations on one shipment. No real business data was seeded or reset during testing. Wait for the user's next scope after this delivery; external AI integration is not implemented or implied by the demo.

Deployment: `make up` applied migration 000037 successfully. Frontend, backend and PostgreSQL are healthy at http://localhost:8088; the API health check confirms database connectivity. Existing records and database volumes were preserved.

## October 9: receipt counts, warehouse scope and optional stock/variant grouping

The eight-part receiving and inventory scope is implemented. New purchase shipments now use **Mark arrived → Receive goods → review costs → post receipt**. The receipt's preview and post require receiving, shipment-view, landed-cost-view and cost-finalization permissions. Posting runs cost calculation, immutable costing/audit writes, receipt, batches and movements in one transaction. Preview tokens bind counts and source costs; identical concurrent retries return the same receipt. Legacy finalized shipments and the legacy costing API remain compatible and immutable.

- **Receive by Carton** enables carton input and disables manual individual-unit entry. Switching modes preserves the total; calculated loose pieces remain visible. Lost cartons and pieces recalculate received quantity; damaged goods reduce sellable quantity. Missing/damaged receipts require visible discrepancy notes. Batch validation or audit failure rolls costing and stock back together.
- Shipment costing no longer shows allocation controls, arrival counts, finalization actions, or selling-price/profit scenarios. Estimates use expected goods. New receipts use the existing default **PURCHASE_VALUE** allocation automatically; warehouse transfers keep their existing quantity allocation. Final costs still include supplier cost, cargo and additional costs. Historical methods/documents are retained.
- Shipment and Inventory costs are labelled **Landed Cost per Carton** and **Landed Cost per Piece**. New costing documents snapshot carton contents. Carton display uses exact decimal multiplication; no batch cost is rewritten.
- Arrange shipment uses the wide overlay. Purchase progress places transit/receiving before completed costs.
- POS/warehouse pricing queries require an inventory or finalized-cost association with the selected warehouse. Empty warehouses return empty results. Switching warehouse closes stale editors; POS ignores barcode results from an earlier warehouse. Inventory closes a selected adjustment when the filter changes. Existing warehouse-safe cart behavior is retained (clear the cart before changing warehouse).
- Inventory **Stock grouping** offers separate batches, combined same-product rows, and groups by brand. Complete server-side groups are paginated, so a combined total never aggregates only one batch page. Each warehouse stays separate. Expand products for original batch costs, expiry, movements and adjustments. These are display groups, not destructive physical merges or weighted-cost rewrites.
- Products **Group variants by brand** uses complete server-side group pagination. Give each flavor/color its own name/SKU and the same Brand. Variants retain independent packaging, stock and warehouse prices; uncheck grouping to list separately. Ungrouped products without a brand remain individual.

No schema migration was required; queries and regenerated sqlc bindings are included. User guide and release notes explain the revised workflow. Verification includes `make check`, `make test-integration`, and 32 Chromium/WebKit browser tests. New regressions cover receipt preview freshness, concurrent retry deduplication, audit/batch failure rollback, exact landed cost, complete groups, independent variant prices, warehouse empty states and receiving carton/piece losses. Initial test runs exposed missing discrepancy-note fixture data and the obsolete expectation that pricing should show a product with no warehouse cost/stock association; both were corrected before the passing suite.

Wait for the next user scope after delivering this work. Preserve the same financial/history controls and light-only appearance.

Deployment: `make up` completed successfully; backend, frontend and PostgreSQL are healthy at http://localhost:8088. The existing database volume and business records were preserved. Final verification passed `make check`, `make test-integration`, and all 32 browser tests, including the added carton/piece loss interactions and wide Arrange shipment assertion.


## Completed purchase corrections — October 10

Super Admin can use **Correct purchase** once all original purchased quantities are allocated to received shipments and no active shipment remains unreceived. Staff cannot correct purchases even when granted every configurable permission. Supplier, dates, invoice reference, currency/rate, product lines, packaging conversions, quantities, prices, discounts, tax and notes are editable; the generated business ID is retained. Saving requires a correction reason.

Migration 000038 stores immutable before/after revisions, author, timestamp, request identity and audit writes transactionally. Concurrent retries deduplicate and stale revisions are rejected. Current purchase screens, searches, supplier history and balances use the latest revision. Original purchases, payment amounts/rates, shipments, receipts, stock movements, finalized batch costs and sales remain unchanged. Physical discrepancies require the existing controlled inventory/return workflows.

Purchase and Currency reports record before/after offsets at the correction timestamp; historical supplier balances use the revision effective at the report cutoff. Existing payment allocations remain linked to the purchase, with MMK conversion when the corrected currency differs. Corrected outstanding MMK uses the revised rate; original payment MMK is retained. New payments require the current revision and cannot predate it. Negative debt is displayed as supplier credit, with no additional payment action.

POST /purchases/:id/corrections is backend-enforced Super Admin only. GET /purchases/:id/corrections requires purchase and cost visibility. The UI provides a required reason, review confirmation, current revision banner and expandable full before/after history.

Verification: `make check` passed Go race/vet and frontend lint/build. `make test-integration` passed exact monetary calculations, required reasons, owner enforcement despite staff permissions, transactional audit rollback, concurrent retries, stale revisions/payments, historical balances, immutable receipt/batch costs, dated report offsets and overpayment credit. All 34 real-stack Chromium/WebKit tests passed, including changing supplier, product, quantity/conversion, dates, reference, currency/rate, discount/tax and notes, viewing history and paying the corrected supplier. The correction history screenshot was visually reviewed. Earlier test failures identified fixture assumptions and an original-rate payment validator; these were resolved before the final passing runs.

Wait for the user's next scope after this delivery. Completed purchase revisions intentionally do not rewrite physical inventory or finalized costing; use controlled adjustments/returns for physical discrepancies.

Deployment: `make up` applied migration 000038 successfully. Frontend, backend and PostgreSQL are healthy at http://localhost:8088; API health confirms database connectivity. Existing database records and volumes were preserved.

## October 19: manual stock, return quantities and account balances

Implemented the user's confirmed scope; see `docs/manual-stock-accounts.md` for accounting rules and workflow details.

- Inventory → Add existing stock is Super Admin-only in middleware and SQL, even for staff granted all configurable permissions. It accepts product/warehouse/packaging, quantity, known actual cost (explicit zero allowed), retail/wholesale base-unit prices, receipt date, expiry and reason. Warehouses can be created inside the form. A product-version check prevents stale packaging from changing the posted quantity. Manual source, finalized batch, adjustment/movement, warehouse prices and audit commit together. Generated business IDs and historical costing remain intact. Positive sellable/damaged adjustments are also owner-only; receipts, legitimate returns and reservations retain their existing permissions.
- Manual batches participate in FIFO sales, reports, transfers and the warehouse price editor. Package prices derive from the entered base-unit prices. Manual stock does not fabricate purchases, supplier debts or purchase-return lineage.
- Returns & refunds history displays product quantities and units alongside the credit and actual refunded amount. Original return/refund integrity and approval rules are retained.
- Accounts & balances supports named MMK bank/cash accounts, current balances and combined total, dated balance observations recorded as adjustments, external deposits with sender, separate personal expenses, immutable reversals, filtered transaction history and running balances. Business expenses remain in Operating expenses. Personal spending, external deposits and reconciliation adjustments do not enter business profit.
- New payments require an account once accounts are configured. POS, customer collections, supplier/transport payments, refunds and paid operating expenses update the selected account atomically; foreign payments use their recorded MMK conversion. Expense reversals follow the original account. Historical unassigned payments stay unassigned; enter opening balances to start account tracking. Payments dated in the future are rejected for tracked accounts. Reconciled periods cannot receive backdated entries; enter subsequent corrections after the latest observation.
- `accounts.view` and `accounts.manage` are separate sensitive permissions. Payment operators can select account names without seeing balances or personal history. No gateway integration or additional roles were introduced.
- Additive migrations 000039–000040 and regenerated sqlc Go bindings are committed with the implementation. No real business data is created or reset by tests.

Verification passed `make check` and PostgreSQL integration, including exact costs, owner enforcement, duplicate/concurrent deposits, historical INR conversion, missing-account rollback, expense reversal lineage, immutable history, and audit-failure rollback. Browser verification passed all 34 existing Chromium/WebKit cases plus the two new manual-stock/sale/refund/account workflows. A transient Safari navigation console error passed on rerun. The new package-label assertion was corrected, and a network failure that left a generated query stale was resolved by running cached sqlc v1.31.1 directly; affected Chrome/Safari workflows then passed. Mobile Accounts screenshots were visually reviewed. Browser suites use separate disposable databases for legacy and account-enabled behavior and preserve their test artifacts in separate directories.

Wait for the user's next scope before adding further modules.

Deployment: `make up` rebuilt the app and completed the migration service successfully. Frontend, backend and PostgreSQL are healthy at http://localhost:8088, and API health reports the database connected. Existing users, records and database volume were preserved.

## 2026-12-20 • production batch 1, Phase 0

Read [production progress](production-progress.md) and [audit](production-readiness-audit.md) before continuing. Baseline 60f5d35 passed all four Make targets using disposable databases, with one login purity warning. No application changes. Migration 53 adds email OTP. The next authorized work in this batch is Phase 1 only. Preserve all business data and the approved v1.2 workflows.

## 2026-12-20 • production batch 1, Phase 1

Completed after fd2f982. Logging now uses static routes and failure classes. Delivery configuration rejects the sample secret with an enabled sender. JSON type matching, staff conflict messages and OTP timer purity corrected. All Phase 1 gates passed including 40 production-bundle browser cases. No business data, schema, deployment or permission changes. See [progress](production-progress.md) for the master plan location, checkpoint and next batch, and [audit](production-readiness-audit.md) for findings and evidence.

Stop here. On “continue next phase” reconcile Git first, then resume Phase 2 and only proceed to Phase 3 if its prerequisite is complete. Keep automated delivery mocked and preserve existing volumes. No live changes approved.

## 2026-12-20 • batch 2, Phase 2

Owner selected OTP-only staging and production. Password API only for explicit local development and isolated tests. See security-hardening.md for rollout gates and recovery. Migration 54 tested only on disposable databases. Do not deploy or reuse existing local images for production. Security checks passed within local scope. Continue to Phase 3 in this batch, then stop.

## 2026-12-20 • batch 2, Phase 3

Phase 2 is 5e21878. Phase 3 adds test-only reconciliation and restore evidence plus enhanced diagnostic SQL. No deployment. The running local database remains on migration 53. Read [progress](production-progress.md), [security](security-hardening.md), [testing](production-testing-report.md) and [audit](production-readiness-audit.md) before continuing. Check Git, preserve the original master plan and use disposable databases. Existing credentials and access still require separate target verification and approval. The next authorized batch begins with Phase 4, then Phase 5 if unblocked. Stop pending continuation.

## 2026-12-20 • batch 3, Phase 4

Migration 55 and the recovery API were verified only in disposable databases. See [counter recovery](production-testing-report.md) for restart evidence and the procedure after lost responses. Preserve request closure history. No live changes. Phase 5 is the last authorized phase of this batch.

## 2026-12-20 • batch 3, Phase 5

Phase 4 is 5214c51. Phase 5 measured synthetic load and deferred inventory cost lookup until after pagination. See [testing record](production-testing-report.md), [progress](production-progress.md) and [audit](production-readiness-audit.md). All local gates passed. Capacity targets remain proposals. Preserve existing databases, account access and financial records. Release on hold. Stop here until continuation, then begin Phase 6 and follow with Phase 7 only if unblocked. Do not deploy.

## 2026-12-20 • batch 4, Phase 6

Encrypted restore rehearsal passed. See [backup guide](backup-and-disaster-recovery.md). No cron installation, offsite transfer or credential change. Continue only with Phase 7 configuration in this batch.

## 2026-12-20 • batch 4, Phase 7

Phase 6 is 0f55178. The Phase 7 checkout was tested with freshly built images in random disposable Compose projects. See [progress](production-progress.md), [deployment guide](production-deployment-guide.md), [recovery](backup-and-disaster-recovery.md) and [evidence](production-testing-report.md). The lab needs age and age-keygen on PATH. No live deployment or change to the existing Compose project. Keep release on hold. Stop until continuation for Phases 8 and 9.

## 2026-12-20 • batch 5, Phase 8

Monitoring tests and failure drills passed. See [operations](operations-runbook.md). No host installation or external notification. Continue only with Phase 9 regression certification this batch.

## 2026-12-20 • batch 5, Phase 9

Phase 8 is 5a0b1bd. Phase 9 completed local certification with 42 passing browser cases per mode. Read [test failures and verification](production-testing-report.md), [audit](production-readiness-audit.md), [progress](production-progress.md) and the original master plan before continuing. Review time synchronization on the target host. No live credentials, rollouts, notifications or owner acceptance performed. Stop pending continuation for Phases 10 and 11.

## 2026-12-20 • batch 6, Phase 10

[Release preparation](release-management.md) passed local checks. No hosted run, release upload or deployment. Check Docker disk space before building. Keep production on hold. Phase 11 requires actual owner acceptance.

## 2026-12-21 • batch 6, Phase 11 blocked

Resume [owner UAT](production-launch-checklist.md) on source 354dcda. [Rehearsal evidence](production-testing-report.md#phase-11-rehearsal) uses synthetic records only. No owner feedback or sign-off received. Collect actual results, address confirmed issues with regressions and record explicit financial and operational acceptance before Phase 12. Do not use the existing shop stack for exercises. Colima had 699 MiB free on its Docker filesystem, so the isolated database used tmpfs. Check space before further builds. No deployment authorized.

## 2026-12-21 • Phase 11 accepted

Owner confirmed UAT was all okay and requested Phase 12. The earlier block is superseded. No defects reported. See the Phase 11 decision in the testing report. Production remains on hold.

## 2026-12-21 • Phase 12 final review • NO-GO

Phase 11 acceptance checkpoint c156d15. All review phases are complete. The [final audit](production-readiness-audit.md) and [test record](production-testing-report.md#phase-12-final-verification) govern next steps. Hold deployment. The first development run had an unexplained new staff session rejection. Both browser modes passed on recheck. Preserve session checks and investigate QA2 with authorized staging evidence. No sealed candidate exists. Request specific authorization before remediation, infrastructure changes, staging or deployment. No further module or phase starts automatically.

## 2026-12-21 • Cloudflare private staging audit

Resume [Phase 0](cloudflare-staging-progress.md) at 9171cf0. Registry shows Z.com nameservers but authoritative answers and owner control remain unverified. Await redacted record inventory and confirmation of the separate VM and loopback design. No staging or account changes made. Production remains NO-GO.

## 2026-12-21 • Cloudflare staging batch 1 complete

[Progress](cloudflare-staging-progress.md) supersedes the initial block. Parent delegation a1/a2/a3 and child NS a1/a3/a4 confirmed independently. All four served the same SOA. Owner approved local isolation. Phase 1 passed on a separate Colima VM with synthetic data and a local HTTPS OTP sink. [Results](cloudflare-staging-test-report.md) and [runbook](cloudflare-staging-runbook.md). Lab stopped, original colima context restored and shop healthy. No DNS or public route changes. Wait for “continue next phase” before Phase 2. Production NO-GO remains.

## 2026-12-21 • Phase 2 waiting for Cloudflare sign-in

Resume [staging Phase 2](cloudflare-staging-progress.md) at 4251bac after the owner signs in to Cloudflare. Z.com dashboard and direct DNS checks confirmed the parent/child mismatch. Private rollback snapshot saved. No DNS, account or staging changes. Verify Free eligibility, pause at payment prompts and obtain separate approval before any cutover or persistent Access grant. No tunnel work yet.

### Phase 2 • sign-in confirmed, onboarding approval pending

Safari showed a signed-in account with no domains listed. Automatic approval review blocked Zero Trust Get started. Resume only after explicit owner approval for Free onboarding and pending zone setup. Keep payment, DNS edits, delegation, Access grants and tunnel publication separate. See [progress](cloudflare-staging-progress.md).

### Phase 2 • Free website added, Zero Trust billing block

Owner authorized Free onboarding only. Domain now listed, scan empty as expected. Automatic approval review blocked Continue to activation. Zero Trust required billing details and overage authorization before the team-name step. No payment details entered or activation submitted. Resume [Phase 2](cloudflare-staging-progress.md) after owner direction. Keep DNS, staging and publication on hold. Do not repeat domain creation.

### 21 December • payment declined, alternative awaiting approval

Use the revised Downloads master plan and [current stop](cloudflare-staging-progress.md). No Zero Trust enrollment, card details or purchases. The locally managed tunnel and Nginx alternative passed a mock-only test. Owner design approval is required before resuming Phase 2. Preserve independent POS OTP and keep the existing staging VM stopped. No public route or Phase 3 work. Cloudflare activation, DNS changes and publication require separate approvals.

### 22 December 2026 • Phase 2 blocked on separate DNS approval

Supersedes earlier staging notes. Design and activation instructions review approved. [Progress](cloudflare-staging-progress.md) and [test evidence](cloudflare-staging-test-report.md) record the assigned Cloudflare pair, unchanged delegation and passed local HTTPS gateway, OTP and regression checks. Staging VM stopped, tester file disabled, volumes retained, shop healthy. Follow the updated Downloads plan and [runbook](cloudflare-staging-runbook.md). Reconfirm source inventory and DS before owner-approved delegation at Z.com. No Phase 3 until Phase 2 passes. No provisioning, public routing, real mail or paid enrollment authorized. Keep the mock offline. Commit and push only after phase completion.

### 22 December • approved registrar change saved and propagated

This supersedes the earlier request for cutover approval. Z.com retained registration and saved exactly bryce.ns.cloudflare.com and laura.ns.cloudflare.com. All four registry authorities and three sampled public resolvers agree. No custom records needed migration. Keep old zone and private rollback records. Do not repeat the cutover. See the [Phase 2 results](cloudflare-staging-test-report.md) and [current stop](cloudflare-staging-progress.md). After Safari is available, confirm the signed-in Free zone is Active and retry direct DNS to bryce. Keep the staging VM offline and wait for separate provisioning and publication approvals. Batch 2 remains open with zero phases counted. Commit and push only once the Phase 2 gate passes.

### 22 December 2026 • Phase 2 complete • batch 2 paused for approval

The signed-in Domains table confirmed Active on Free. The registry, three public resolvers and laura agreed. Direct bryce queries still failed from the Mac. See [test evidence](cloudflare-staging-test-report.md) and repeat that check from another network before publication. No repeat registrar change. No shop or database work. Keep the offline mail fixture private. Only Phase 3 remains in this batch. Wait for specific approval to verify no-card eligibility and provision a locally managed named tunnel. Keep credentials outside Git. No DNS route, public canary or application publication without separate permission. Stop after Phase 3 or any blocker.

### 22 December • Phase 3 provisioned, awaiting separate route approval

Batch 2 remains open. Reuse pwint-pos-staging and cloudflared 2026.12.2. Zero connections and no DNS route. Only the isolated HTTPS gateway may use 127.0.0.1:18088. Independent Bryce and Laura SOA checks matched. Local Bryce TCP remains unavailable. Staging stopped and testers disabled. [Runbook](cloudflare-staging-runbook.md) covers private credential separation, offline validation and the publication hold. Keep the lab mail fixture disconnected. Require explicit protected canary approval, then separate POS publication approval. No Phase 4 or phase completion commit yet.

### 22 December • public static canary disconnected

The approved staging route exists. Do not recreate it or run the host connector against the offline POS. Zero connections verified. See [shutdown drill and remaining tests](cloudflare-staging-test-report.md). Keep the tunnel off pending review of the failed disconnected-response check and a working trusted external TLS client. Only static canary retesting can be considered next. No POS approval, Phase 4 or phase completion commit. Batch 2 remains in Phase 3.

### 27 December 2026 • Phases 3 and 4 complete

The approved isolated synthetic staging application passed connector readiness, QUIC and HTTP/2 transport, public gateway authentication, cache and origin-isolation checks, owner desktop acceptance and restricted staff mobile permission checks at `https://staging.pwintthitdistribution.shop`. The previous invalid-credential timeout did not recur. The owner-only tester credential file remains outside Git. Phase 5 is not started. Stop and revoke access before beginning operations review.

## 28 December 2026 • security cleanup complete

The preceding pending-rotation notes are superseded. A restricted Resend Sending key for verified `mail.pwintthitdistribution.shop` is stored privately with sender `otp@mail.pwintthitdistribution.shop`. The failed `hta.us.ci` domain remains untouched. Cloudflare has exactly the DKIM TXT and two SPF CNAME records required by Resend, with receiving disabled and no MX record.

An isolated PostgreSQL-only maintenance window rotated the three staging database role passwords and revoked 15 active POS sessions. The sole active SUPER_ADMIN fixture remains the existing `shinpyaung4@gmail.com` account. It did not match the newly supplied address, so no identity change was made. The disconnected Cloudflare tunnel token was rotated and the private runtime credential passed ingress validation. Keep the VM, services and tunnel stopped. Bryce DNS reachability and temporary Resend IP pinning remain open limitations. Do not repeat completed OTP, mobile-login or regression work, and obtain separate approval before reconnecting staging.
