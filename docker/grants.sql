BEGIN;
SET ROLE pwint_owner;
REVOKE ALL ON SCHEMA app FROM PUBLIC;
GRANT USAGE ON SCHEMA app TO pwint_api;
REVOKE EXECUTE ON ALL FUNCTIONS IN SCHEMA app FROM PUBLIC;
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA app TO pwint_api;
GRANT SELECT, INSERT, UPDATE ON ALL TABLES IN SCHEMA app TO pwint_api;
REVOKE INSERT, UPDATE ON app.roles FROM pwint_api;
REVOKE UPDATE ON app.audit_logs, app.closed_checkout_requests FROM pwint_api;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA app TO pwint_api;
-- Include the invoker-rights account removal function's dynamically named tables.
GRANT DELETE ON app.account_delete_scope, app.catalog_barcodes, app.customer_prices,
 app.email_otp_challenges, app.login_throttles, app.product_images, app.product_units,
 app.transportation_stages, app.user_permissions, app.account_entries, app.account_changes,
 app.person_transactions, app.creditor_repayment_reversals, app.creditor_repayments,
 app.supplier_payment_requests, app.transport_payment_requests, app.expense_reversal_payments,
 app.payment_allocations, app.attachment_links, app.approvals, app.payments, app.money_accounts TO pwint_api;
COMMIT;
