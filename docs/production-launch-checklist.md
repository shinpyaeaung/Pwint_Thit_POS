# Pwint Thit POS v1.2.0 • Launch checklist

**HOLD • Phase 11 accepted, release gates outstanding.** On 21 December 2026 the local rehearsal used source `354dcdaf2b6da4acf5ad0d7e104a0c16312f0dc8`. No sealed release candidate has been accepted. [Test evidence](production-testing-report.md#phase-11-rehearsal) · [User guide](user-guide.md) · [Open findings](production-readiness-audit.md)

## Private staging evidence • 27 December 2026

Cloudflare private staging is **PRIVATE STAGING VERIFIED** for synthetic data. The owner confirmed phone access without VPN and Gmail OTP login. Phase 5 operations verified the Resend path, loopback gateway, isolated database, stop/restart persistence, integrity checks, temporary backup/restore and monitoring tests. The staging Mac, Colima profile and foreground connector are stopped with the staging volume retained. These results support staging acceptance and do not close the separate VPS production gates below.

## Run the owner session

Use a dedicated test database with fake staff, customers, supplier, accounts and barcodes. Confirm the test environment with the facilitator before posting anything. Never use the ordinary shop database. Use mock email. Record the build, date, tester, device, starting stock and balances privately. Run independent examples with unique items and accounts. Keep the same sale across its related checks. Compare changes against opening figures.

Only the owner uses SUPER_ADMIN here. Manager, cashier, warehouse and accounting describe duties of separate STAFF_ADMIN test users. Record their actual grants. Use the owner for setup and approvals outside each person's duties. Confirm a denied action with the relevant staff login before testing privileged actions. See backend/internal/permissions/permissions.go and backend/internal/authz/authz.go.

Tick only after a person has exercised the row. For each ID record actual result, pass/fail, comments and sanitized issue reference. The figures below are synthetic examples. Automated observations are in the report. Owner accepted UAT overall on 21 December. Unchecked rows lack individual observations and are available for staging retests.

### Owner and manager

- [ ] U01 • Owner creates staff with no grants. Sign in on a narrow phone screen, paste a mock OTP, reload, then grant and revoke dashboard access. Confirm access follows grants, restricted links fail and private balances remain hidden. Check sign-out.
- [ ] U02 • Manager creates a supplier and barcoded product with photo, 12 bottles per carton. Reopen by barcode. Post a purchase, reopen by generated ID and arrange a partial shipment. Check the historical conversion after a new rate is saved. Stock must stay unchanged before receipt.
- [ ] U03 • Accounting records 20,000 MMK against 50,000 transport due. Verify 30,000 remains. Settle supplier debt separately and confirm transport still shows 30,000. Owner checks a dated reversal on a separate eligible unpaid, unshipped purchase. Earlier report totals must remain intact.

### Warehouse

- [ ] U04 • Mark five cartons arrived. Enter five missing and five damaged bottles with notes, batch and expiry. Expect 55 received, 50 sellable. Confirm 120,800.2468 MMK landed total would give 2,416.004936 per sellable bottle. For other totals divide by 50. Post once and check the batch and receipt movement.
- [ ] U05 • Reserve 12 of those 50 with a reason. Check 38 available and the movement history. Separately quarantine a damaged item and record a shortage. Check available stock and both reasons. Verify expired stock cannot be sold.
- [ ] U06 • Transfer six units from a separate batch costing 100 each with 60 cargo. Check both warehouses after receipt. Expect six units moved, original batch retained, destination cost 110 per unit on an empty destination and source cost unchanged.

### Cashier and manager

- [ ] U07 • Set warehouse prices and sell one carton plus one bottle from eligible stock. Compare both lines, tender and invoice. Expect 13 bottles deducted once. Verify FIFO against known cost layers with the owner. A restricted cashier must be unable to approve a below-cost sale. Verify an authorized approval and reason in history.
- [ ] U08 • On mobile check cart, checkout and invoice controls. Print a synthetic invoice on the intended printer. Check paper fit, Myanmar text, item quantities, currency, totals and payment details. Confirm internal costs and controls are absent.
- [ ] U09 • Use a named customer with special pricing. Sell 500,000 MMK on partial payment of 300,000. Check 200,000 due. Collect it once, verify paid status and confirm revenue did not increase on collection.
- [ ] U10 • Return one sellable unit from a paid sale. Check the original batch, exact refund, approval and account debit. Try returning beyond the sold quantity and expect rejection. On a separate sale link an exchange to its replacement invoice. Check both records.
- [ ] U11 • Have the facilitator interrupt the checkout response in isolation. Keep the original cart, reload and use **Check sale status**. Match one invoice, one debit to stock and one payment to the same sale. Never create a new sale to resolve uncertainty.

### Accounting and owner

- [ ] U12 • In a fresh example sell two units at 150 each with landed cost 100 each. Return one for 150 and post a paid operating expense of 20. Verify net sales 150, cost 100, gross 50 and net 30 MMK. Reverse the expense with a reason and verify net 50 with both entries retained.
- [ ] U13 • Reconcile each bank and cash account to its opening balance plus receipts less refunds and payments. Verify a personal withdrawal changes cash without changing business profit. Compare dashboard and reports using the same Myanmar period. Confirm staff without profit access cannot see it.

## Acceptance record

| Evidence | Status |
|---|---|
| Human results U01–U13, devices, dates, tester duties and feedback | Individual details not supplied |
| Issues, severity, disposition, regression and retest evidence | No defects reported |
| Owner decision on financial accuracy and operational suitability, date and tested revision | Owner accepted UAT overall on 21 December 2026 and requested Phase 12. Exact owner build unspecified |
| Separate production authorization | Not granted |

Report failures by ID with expected and observed behavior. Reproduce on synthetic data, fix confirmed defects with regression coverage, then repeat affected checks on the new revision. Keep identities and sensitive evidence outside Git. Record a sanitized acceptance reference here and in the testing report.

## Phase 12 decision • NO-GO • 21 December 2026

- [x] Record [owner UAT acceptance](production-testing-report.md#phase-11-decision) and the [final readiness decision](production-readiness-audit.md).
- [x] Review source c156d15, check dependencies and exercise local recovery and encrypted restore.

### Gates to reopen before launch

- [ ] Resolve all P0/P1 findings and review outstanding risks.
- [ ] Identify the exact candidate and digest. Repeat critical builds, security, browser, concurrency, ledger, stock and rollback checks.
- [ ] Verify live OTP delivery and recovery, session controls, private database, firewall, secrets, domain and HTTPS.
- [ ] Confirm backup schedule, retention, restore and recovery objectives on the target.
- [ ] Verify agreed load targets, monitoring, external alerts and on-call response.
- [ ] Verify hosted release controls, staging migration, smoke tests and rollback on matching artifacts.
- [ ] Reconfirm acceptance against the staged version, obtain a new GO decision and secure separate explicit go-live approval.
