package purchasing_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/authn"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/authz"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/database"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/httpapi"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/migrate"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/purchasing"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/receiving"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/shipments"
	"github.com/shinpyaeaung/Pwint_Thit_POS/backend/internal/testutil"
	"io"
	"log/slog"
	"math/big"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestPurchasingIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx := context.Background()
	conn := testutil.Database(t)
	testutil.ReconcileAfter(t, conn)
	if err := migrate.Up(ctx, conn, os.DirFS("../../../database/migrations")); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(conn.Config().ConnString())
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.Database = conn.Config().Database
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	const owner = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	const staff = "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBA"
	for i, token := range []string{owner, staff} {
		role := "SUPER_ADMIN"
		name := "owner"
		if i == 1 {
			role = "STAFF_ADMIN"
			name = "staff"
		}
		h := sha256.Sum256([]byte(token))
		_, err = conn.Exec(ctx, `WITH u AS (INSERT INTO app.users(username,display_name,password_hash,role_code) VALUES($1,$1,'test-only-placeholder-hash',$2) RETURNING id) INSERT INTO app.user_sessions(user_id,token_hash,expires_at) SELECT id,$3,now()+interval '1 hour' FROM u`, name, role, h[:])
		if err != nil {
			t.Fatal(err)
		}
	}
	testutil.SeedPaymentAccount(t, conn)
	q := database.New(pool)
	a := authz.New(q)
	r := httpapi.New(q, slog.New(slog.NewJSONHandler(io.Discard, nil)), a, authn.New(pool, authn.Options{AllowedOrigins: []string{"http://app.test"}}))
	purchasing.New(pool).Register(r, a)
	shipments.New(pool).Register(r, a)
	receiving.New(pool).Register(r, a)
	raw := func(method, path string, body any, token string) *httptest.ResponseRecorder {
		data, _ := json.Marshal(testutil.WithPaymentAccount(path, body))
		req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(string(data)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "http://app.test")
		req.Header.Set("X-Pwint-Thit-Request", "1")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	call := func(method, path string, body any, token string, want int) map[string]any {
		t.Helper()
		w := raw(method, path, body, token)
		if w.Code != want {
			t.Fatalf("%s %s got %d want %d: %s", method, path, w.Code, want, w.Body.String())
		}
		v := map[string]any{}
		if w.Code != 204 {
			if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
				t.Fatal(err)
			}
		}
		return v
	}

	_, err = conn.Exec(ctx, `INSERT INTO app.suppliers(id,code,name) VALUES('00000000-0000-0000-0000-000000000001','SUP','Supplier'); INSERT INTO app.products(id,sku,name,base_unit_code) VALUES('00000000-0000-0000-0000-000000000002','TEA','Tea','BOTTLE'); INSERT INTO app.product_units(product_id,unit_code,units_per_pack,is_default_purchase,is_default_sale) VALUES('00000000-0000-0000-0000-000000000002','CARTON',12,true,true)`)
	if err != nil {
		t.Fatal(err)
	}
	supplier := "00000000-0000-0000-0000-000000000001"
	rate := func(value, date string) map[string]any {
		return call("POST", "/exchange-rates", map[string]any{"currency_code": "INR", "mmk_per_unit": value, "effective_at": date, "source": "Supplier quotation"}, owner, 201)
	}
	call("POST", "/exchange-rates", map[string]any{"currency_code": "INR", "foreign_amount": "100", "mmk_amount": "4450", "effective_at": "2025-12-01T00:00:00Z", "source": "100 INR quote"}, owner, 201)
	call("POST", "/exchange-rates", map[string]any{"currency_code": "INR", "foreign_amount": "100", "mmk_amount": "4450", "mmk_per_unit": "99", "effective_at": "2025-12-01T00:00:00Z", "source": "Tampered quote"}, owner, 400)
	call("POST", "/exchange-rates", map[string]any{"currency_code": "INR", "foreign_amount": "0", "mmk_amount": "4450", "effective_at": "2025-12-01T00:00:00Z", "source": "Zero denominator"}, owner, 400)

	jan := rate("25", "2026-01-01T00:00:00Z")
	input := func(key, number string) map[string]any {
		return map[string]any{"request_id": key, "purchase_number": number, "supplier_id": supplier, "supplier_invoice_number": number, "purchased_at": "2026-01-15T00:00:00Z", "due_date": "2026-02-15", "currency_code": "INR", "mmk_per_unit": "25", "exchange_rate_id": jan["id"], "items": []map[string]any{{"product_id": "00000000-0000-0000-0000-000000000002", "unit_code": "CARTON", "quantity": "2", "units_per_pack": "12", "unit_price_original": "5000", "discount_original": "0", "tax_original": "0"}}}
	}
	body := input("10000000-0000-0000-0000-000000000001", "JAN-001")
	call("GET", "/purchases", nil, "", 401)
	call("POST", "/purchases", body, staff, 403)
	p := call("POST", "/purchases", body, owner, 201)
	id := p["id"].(string)
	if p["total_original"] != "10000.0000" || p["total_mmk"] != "250000.0000" || p["status"] != "POSTED" {
		t.Fatal("conversion", p)
	}
	if p["items"].([]any)[0].(map[string]any)["base_quantity"] != "24.000000" {
		t.Fatal("packaging snapshot")
	}
	retry := call("POST", "/purchases", body, owner, 200)
	if retry["id"] != id {
		t.Fatal("duplicate retry")
	}
	body["notes"] = "changed"
	call("POST", "/purchases", body, owner, 409)
	delete(body, "notes")
	march := rate("27", "2026-03-01T00:00:00Z")
	body2 := input("10000000-0000-0000-0000-000000000002", "MAR-001")
	body2["purchased_at"] = "2026-03-15T00:00:00Z"
	body2["due_date"] = "2026-04-15"
	body2["exchange_rate_id"] = march["id"]
	body2["mmk_per_unit"] = "27"
	call("POST", "/purchases", body2, owner, 201)
	historical := call("GET", "/purchases/"+id, nil, owner, 200)
	if historical["total_mmk"] != "250000.0000" || historical["mmk_per_unit"] != "25.0000000000" {
		t.Fatal("history changed", historical)
	}
	balance := call("GET", "/suppliers/"+supplier+"/balance", nil, owner, 200)
	if balance["total_outstanding_mmk"] != "520000.0000" {
		t.Fatal("balance", balance)
	}
	// Balances subtract posted allocations at the purchase's historical rate, not today's quote.
	_, err = conn.Exec(ctx, `WITH payment AS (INSERT INTO app.payments(payment_number,direction,method,currency_code,amount_original,mmk_per_unit,supplier_id,paid_at,recorded_by) SELECT 'PAY-JAN','OUT','CASH','MMK',50000,1,$1,now(),id FROM app.users WHERE username='owner' RETURNING id) INSERT INTO app.payment_allocations(payment_id,purchase_id,settlement_mmk,applied_mmk,applied_original) SELECT id,$2,50000,50000,2000 FROM payment`, supplier, id)
	if err != nil {
		t.Fatal(err)
	}
	_, err = conn.Exec(ctx, `UPDATE app.payments SET status='POSTED',posted_at=now() WHERE payment_number='PAY-JAN'`)
	if err != nil {
		t.Fatal(err)
	}
	balance = call("GET", "/suppliers/"+supplier+"/balance", nil, owner, 200)
	if balance["total_outstanding_mmk"] != "470000.0000" {
		t.Fatal("settled balance", balance)
	}
	paid := call("GET", "/purchases/"+id, nil, owner, 200)
	if paid["outstanding_original"] != "8000.0000" || paid["amount_paid_mmk"] != "50000.0000" {
		t.Fatal("purchase payment", paid)
	}
	for _, sql := range []string{`UPDATE app.exchange_rates SET mmk_per_unit=99`, `UPDATE app.purchases SET mmk_per_unit=99`, `UPDATE app.purchase_items SET unit_price_original=99`, `UPDATE app.purchase_amounts SET amount_original=99`} {
		if _, e := conn.Exec(ctx, sql); e == nil {
			t.Fatal("history mutable", sql)
		}
	}
	_, err = conn.Exec(ctx, `UPDATE app.products SET name='Renamed tea';UPDATE app.product_units SET units_per_pack=24`)
	if err != nil {
		t.Fatal(err)
	}
	historical = call("GET", "/purchases/"+id, nil, owner, 200)
	line := historical["items"].([]any)[0].(map[string]any)
	if line["product_name"] != "Tea" || line["units_per_pack"] != "12.000000" {
		t.Fatal("catalog changed history")
	}
	bad := input("10000000-0000-0000-0000-000000000003", "BAD")
	call("POST", "/purchases", bad, owner, 409) // stale packaging
	bad["items"].([]map[string]any)[0]["units_per_pack"] = "24"
	bad["mmk_per_unit"] = "NaN"
	call("POST", "/purchases", bad, owner, 400)
	bad["mmk_per_unit"] = "25.00000000001"
	call("POST", "/purchases", bad, owner, 400)
	bad["mmk_per_unit"] = "25"
	bad["exchange_rate_id"] = march["id"]
	call("POST", "/purchases", bad, owner, 400)
	bad["mmk_per_unit"] = "27"
	call("POST", "/purchases", bad, owner, 400) // future quote
	bad["currency_code"] = "MMK"
	bad["exchange_rate_id"] = ""
	call("POST", "/purchases", bad, owner, 400)
	bad["mmk_per_unit"] = "1"
	bad["items"].([]map[string]any)[0]["discount_original"] = "99999"
	call("POST", "/purchases", bad, owner, 400)
	if got := call("GET", "/purchases?q=BAD", nil, owner, 200); got["total"] != float64(0) {
		t.Fatal("partial write")
	}
	bad["items"].([]map[string]any)[0]["discount_original"] = "0"
	bad["items"].([]map[string]any)[0]["quantity"] = "0.1"
	bad["items"].([]map[string]any)[0]["unit_price_original"] = "0.123456"
	exact := call("POST", "/purchases", bad, owner, 201)
	if exact["total_original"] != "0.0123" || exact["total_mmk"] != "0.0123" {
		t.Fatal("precision", exact)
	}
	grant := func(codes ...string) {
		t.Helper()
		for _, code := range codes {
			_, e := conn.Exec(ctx, `INSERT INTO app.user_permissions(user_id,permission_code,granted_by) SELECT s.id,$1,o.id FROM app.users s CROSS JOIN app.users o WHERE s.username='staff' AND o.username='owner' ON CONFLICT DO NOTHING`, code)
			if e != nil {
				t.Fatal(e)
			}
		}
	}
	grant("purchases.view", "suppliers.view")
	hidden := call("GET", "/purchases/"+id, nil, staff, 200)
	if _, ok := hidden["total_original"]; ok {
		t.Fatal("cost leaked")
	}
	if _, ok := hidden["items"].([]any)[0].(map[string]any)["unit_price_original"]; ok {
		t.Fatal("line cost leaked")
	}
	call("GET", "/suppliers/"+supplier+"/balance", nil, staff, 403)
	call("GET", "/purchase-options?kind=products", nil, staff, 403)
	grant("purchases.create", "purchases.view_cost")
	manual := input("10000000-0000-0000-0000-000000000004", "MANUAL")
	manual["exchange_rate_id"] = ""
	manual["items"].([]map[string]any)[0]["units_per_pack"] = "24"
	call("POST", "/purchases", manual, staff, 403)
	manual["exchange_rate_id"] = jan["id"]
	call("POST", "/purchases", manual, staff, 201)
	call("POST", "/exchange-rates", map[string]any{}, staff, 403)
	call("POST", "/currencies", map[string]any{"code": "EUR", "name": "Euro", "minor_units": 2}, staff, 403)
	call("POST", "/currencies", map[string]any{"code": "EUR", "name": "Euro", "minor_units": 2}, owner, 201)
	call("POST", "/currencies", map[string]any{"code": "EUR", "name": "Euro", "minor_units": 2}, owner, 409)
	call("GET", "/purchases?page_size=101", nil, owner, 400)
	if got := call("GET", "/purchases?currency=INR&page_size=1", nil, owner, 200); got["total"] != float64(3) || len(got["purchases"].([]any)) != 1 {
		t.Fatal("pagination", got)
	}
	var audits int
	if err = conn.QueryRow(ctx, `SELECT count(*) FROM app.audit_logs WHERE entity_type='purchases' AND entity_id=$1`, id).Scan(&audits); err != nil || audits != 1 {
		t.Fatal("audit/idempotency", audits, err)
	}
	concurrent := input("10000000-0000-0000-0000-000000000005", "RACE")
	concurrent["items"].([]map[string]any)[0]["units_per_pack"] = "24"
	var wg sync.WaitGroup
	codes := make(chan int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); codes <- raw("POST", "/purchases", concurrent, owner).Code }()
	}
	wg.Wait()
	close(codes)
	counts := map[int]int{}
	for code := range codes {
		counts[code]++
	}
	if counts[201] != 1 || counts[200] != 1 {
		t.Fatal("concurrent retry", counts)
	}

	// v1.2: generated IDs remain stable on request retries and a clean purchase
	// can be reversed without changing its immutable monetary snapshot.
	automatic := input("10000000-0000-0000-0000-000000000006", "")
	automatic["items"].([]map[string]any)[0]["units_per_pack"] = "24"
	generated := call("POST", "/purchases", automatic, owner, 201)
	generatedID := generated["id"].(string)
	if !strings.HasPrefix(generated["purchase_number"].(string), "PUR-") {
		t.Fatal("missing generated purchase number", generated)
	}
	again := call("POST", "/purchases", automatic, owner, 200)
	if again["purchase_number"] != generated["purchase_number"] {
		t.Fatal("retry changed business number")
	}
	call("GET", "/purchases/"+generatedID+"/workflow", nil, staff, 403)
	workflow := call("GET", "/purchases/"+generatedID+"/workflow", nil, owner, 200)
	if len(workflow["choices"].([]any)) != 1 || len(workflow["shipments"].([]any)) != 0 {
		t.Fatal("initial progress", workflow)
	}
	call("POST", "/purchases/"+generatedID+"/reverse", map[string]any{"reason": "Duplicate purchase correction"}, staff, 403)
	call("POST", "/purchases/"+generatedID+"/reverse", map[string]any{"reason": "Duplicate purchase correction"}, owner, 204)
	reversed := call("GET", "/purchases/"+generatedID, nil, owner, 200)
	if reversed["status"] != "REVERSED" || reversed["total_mmk"] != generated["total_mmk"] {
		t.Fatal("reversal altered historical cost", reversed)
	}
	call("POST", "/purchases/"+generatedID+"/reverse", map[string]any{"reason": "Duplicate reversal"}, owner, 409)

	// Historical balances retain a purchase before its reversal event; purchase
	// activity includes an equal opposite event without rewriting January.
	priorReport, e := q.ReportSupplierPayables(ctx, database.ReportSupplierPayablesParams{StartOn: "2026-01-01", EndOn: "2026-01-31", PageSize: 100})
	if e != nil {
		t.Fatal(e)
	}
	var reversalReport map[string]any
	if e = json.Unmarshal(priorReport, &reversalReport); e != nil {
		t.Fatal(e)
	}
	found := false
	for _, row := range reversalReport["rows"].([]any) {
		if row.(map[string]any)["id"] == generatedID {
			found = true
		}
	}
	if !found {
		t.Fatal("reversal erased historical supplier balance", reversalReport)
	}
	activity, e := q.ReportPurchases(ctx, database.ReportPurchasesParams{StartOn: "2000-01-01", EndOn: "2099-12-31", PageSize: 100})
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(activity, &reversalReport); e != nil {
		t.Fatal(e)
	}
	net := new(big.Rat)
	events := 0
	for _, row := range reversalReport["rows"].([]any) {
		v := row.(map[string]any)
		if v["reference"] == generated["purchase_number"] {
			amount, ok := new(big.Rat).SetString(v["amount_mmk"].(string))
			if !ok {
				t.Fatal(v)
			}
			net.Add(net, amount)
			events++
		}
	}
	if events != 2 || net.Sign() != 0 {
		t.Fatal("purchase reversal did not offset immutable original", events, net)
	}
	if _, e = conn.Exec(ctx, "DELETE FROM app.purchase_reversals WHERE purchase_id=$1", generatedID); e == nil {
		t.Fatal("reversal history was mutable")
	}

	t.Run("supplier payment ledger", func(t *testing.T) {
		data := input("99999999-0000-0000-0000-000000000001", "PAYMENT-TEST")
		data["items"].([]map[string]any)[0]["units_per_pack"] = "24"
		doc := call("POST", "/purchases", data, owner, 201)
		path := "/purchases/" + doc["id"].(string) + "/payments"
		payment := map[string]any{"request_id": "99999999-0000-0000-0000-000000000002", "amount": "4000", "method_code": "KBZPAY", "paid_at": "2026-10-05T12:00:00+06:30", "reference_number": "KBZ-REF", "bank_account": "Account", "notes": "First payment"}
		call("POST", path, payment, staff, 403)
		first := call("POST", path, payment, owner, 200)
		if len(first["payments"].([]any)) != 1 {
			t.Fatal(first)
		}
		retry := call("POST", path, payment, owner, 200)
		if len(retry["payments"].([]any)) != 1 {
			t.Fatal("duplicate retry", retry)
		}
		payment["amount"] = "4001"
		call("POST", path, payment, owner, 409)
		payment["request_id"] = "99999999-0000-0000-0000-000000000003"
		payment["amount"] = "6001"
		call("POST", path, payment, owner, 409)

		// A failure after the payment/allocation writes must roll back all of them.
		if _, e := conn.Exec(ctx, `CREATE FUNCTION app.fail_supplier_payment_audit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.action='supplier_payments.create' THEN RAISE EXCEPTION 'injected audit failure'; END IF; RETURN NEW; END $$; CREATE TRIGGER fail_supplier_payment_audit BEFORE INSERT ON app.audit_logs FOR EACH ROW EXECUTE FUNCTION app.fail_supplier_payment_audit()`); e != nil {
			t.Fatal(e)
		}
		payment["amount"] = "1"
		call("POST", path, payment, owner, 503)
		afterFailure := call("GET", path, nil, owner, 200)
		if len(afterFailure["payments"].([]any)) != 1 {
			t.Fatal("partial payment committed", afterFailure)
		}
		if _, e := conn.Exec(ctx, `DROP TRIGGER fail_supplier_payment_audit ON app.audit_logs; DROP FUNCTION app.fail_supplier_payment_audit()`); e != nil {
			t.Fatal(e)
		}
		payment["amount"] = "6000"
		var wg sync.WaitGroup
		codes := make(chan int, 2)
		for i, key := range []string{"99999999-0000-0000-0000-000000000004", "99999999-0000-0000-0000-000000000005"} {
			_ = i
			wg.Add(1)
			go func(key string) {
				defer wg.Done()
				p := map[string]any{}
				for k, v := range payment {
					p[k] = v
				}
				p["request_id"] = key
				codes <- raw("POST", path, p, owner).Code
			}(key)
		}
		wg.Wait()
		close(codes)
		ok, denied := 0, 0
		for code := range codes {
			if code == 200 {
				ok++
			} else if code == 409 {
				denied++
			} else {
				t.Fatal(code)
			}
		}
		if ok != 1 || denied != 1 {
			t.Fatal("concurrent overpayment", ok, denied)
		}
		result := call("GET", "/purchases/"+doc["id"].(string), nil, owner, 200)
		if result["outstanding_original"] != "0.0000" || result["payment_status"] != "PAID" {
			t.Fatal(result)
		}
		call("GET", "/supplier-payments?payment_status=PAID", nil, owner, 200)
		call("POST", "/supplier-payment-methods", map[string]any{"code": "TEST_BANK", "name": "Test bank", "category": "BANK_TRANSFER"}, owner, 201)
		if _, e := conn.Exec(ctx, `UPDATE app.payments SET notes='overwritten' WHERE id=(SELECT payment_id FROM app.supplier_payment_requests WHERE request_id='99999999-0000-0000-0000-000000000002')`); e == nil {
			t.Fatal("payment history mutable")
		}
	})
	t.Run("completed purchase correction", func(t *testing.T) {
		if _, e := conn.Exec(ctx, `UPDATE app.product_units SET units_per_pack=12 WHERE product_id='00000000-0000-0000-0000-000000000002' AND unit_code='CARTON'`); e != nil {
			t.Fatal(e)
		}
		original := call("POST", "/purchases", input("c1000000-0000-0000-0000-000000000001", "CORRECTION-PO"), owner, 201)
		id := original["id"].(string)
		change := input("c2000000-0000-0000-0000-000000000001", "CORRECTION-PO")
		body := map[string]any{"version": "0", "reason": "Correct supplier invoice entry", "purchase": change}
		call("POST", "/purchases/"+id+"/corrections", body, owner, 409) // Not yet received.
		warehouse := call("POST", "/warehouses", map[string]any{"code": "CORRECTION", "name": "Correction warehouse"}, owner, 201)
		shipment := call("POST", "/shipments", map[string]any{"request_id": "c3000000-0000-0000-0000-000000000001", "start_location": "Supplier", "destination_warehouse_id": warehouse["id"], "items": []map[string]any{{"purchase_item_id": original["items"].([]any)[0].(map[string]any)["id"], "expected_quantity": "24"}}}, owner, 201)
		sid := shipment["id"].(string)
		for _, status := range []string{"IN_TRANSIT", "ARRIVED"} {
			sh := call("GET", "/shipments/"+sid, nil, owner, 200)
			call("PUT", "/shipments/"+sid+"/status", map[string]any{"version": sh["version"], "status": status, "shipped_at": "2026-01-16T00:00:00Z", "arrived_at": "2026-01-17T00:00:00Z"}, owner, 204)
		}
		info := call("GET", "/receiving/shipments/"+sid, nil, owner, 200)
		receipt := map[string]any{"request_id": "c4000000-0000-0000-0000-000000000001", "shipment_id": sid, "version": info["version"], "received_at": "2026-01-18T00:00:00Z", "finalize_costs": true, "items": []map[string]any{{"shipment_item_id": info["items"].([]any)[0].(map[string]any)["id"], "carton_size": "12", "received_cartons": "2", "received_units": "0", "damaged_quantity": "0", "batch_number": "CORRECTION-BATCH"}}}
		receipt["preview_token"] = call("POST", "/receiving/preview", receipt, owner, 200)["preview_token"]
		call("POST", "/receiving", receipt, owner, 201)
		payment := map[string]any{"request_id": "c5000000-0000-0000-0000-000000000001", "amount": "1000", "method_code": "CASH", "paid_at": "2026-01-20T00:00:00Z"}
		call("POST", "/purchases/"+id+"/payments", payment, owner, 200)
		if _, e := conn.Exec(ctx, `INSERT INTO app.user_permissions(user_id,permission_code,granted_by) SELECT s.id,p.code,o.id FROM app.users s CROSS JOIN app.users o CROSS JOIN app.permissions p WHERE s.username='staff' AND o.username='owner' ON CONFLICT DO NOTHING`); e != nil {
			t.Fatal(e)
		}
		call("POST", "/purchases/"+id+"/corrections", body, staff, 403)
		body["reason"] = "  "
		call("POST", "/purchases/"+id+"/corrections", body, owner, 400)
		body["reason"] = "Correct supplier invoice entry"
		change["mmk_per_unit"] = "30"
		change["exchange_rate_id"] = ""
		change["supplier_invoice_number"] = "CORRECTED-INV"
		change["notes"] = "Correction note"
		change["due_date"] = "2026-03-01"
		item := change["items"].([]map[string]any)[0]
		item["quantity"] = "3"
		item["units_per_pack"] = "10"
		item["unit_price_original"] = "4000"
		item["discount_original"] = "200"
		item["tax_original"] = "100"
		if _, e := conn.Exec(ctx, `CREATE FUNCTION app.fail_correction_audit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.action='purchases.correct' THEN RAISE EXCEPTION 'test'; END IF; RETURN NEW; END $$;CREATE TRIGGER fail_correction_audit BEFORE INSERT ON app.audit_logs FOR EACH ROW EXECUTE FUNCTION app.fail_correction_audit()`); e != nil {
			t.Fatal(e)
		}
		call("POST", "/purchases/"+id+"/corrections", body, owner, 503)
		if call("GET", "/purchases/"+id, nil, owner, 200)["correction_version"] != "0" {
			t.Fatal("failed audit left correction")
		}
		if _, e := conn.Exec(ctx, `DROP TRIGGER fail_correction_audit ON app.audit_logs`); e != nil {
			t.Fatal(e)
		}
		codes := make(chan int, 2)
		var wg sync.WaitGroup
		for n := 0; n < 2; n++ {
			wg.Add(1)
			go func() { defer wg.Done(); codes <- raw("POST", "/purchases/"+id+"/corrections", body, owner).Code }()
		}
		wg.Wait()
		close(codes)
		for code := range codes {
			if code != 200 {
				t.Fatal("duplicate correction", code)
			}
		}
		corrected := call("POST", "/purchases/"+id+"/corrections", body, owner, 200)
		if corrected["correction_version"] != "1" || corrected["total_original"] != "11900.0000" || corrected["total_mmk"] != "357000.0000" || corrected["outstanding_original"] != "10900.0000" || corrected["outstanding_mmk"] != "327000.0000" {
			t.Fatal(corrected)
		}
		var balance string
		if e := conn.QueryRow(ctx, `SELECT app.purchase_balance($1,'2026-02-01')->>'outstanding_mmk'`, id).Scan(&balance); e != nil || balance != "225000.0000" {
			t.Fatal("historical balance changed", balance, e)
		}
		var cost, quantity string
		if e := conn.QueryRow(ctx, `SELECT b.actual_unit_cost_mmk::text,i.available_quantity::text FROM app.batches b JOIN app.inventory i ON i.batch_id=b.id WHERE b.batch_number='CORRECTION-BATCH'`).Scan(&cost, &quantity); e != nil || cost != "10416.66666667" || quantity != "24.000000" {
			t.Fatal("historical stock changed", cost, quantity, e)
		}
		payment["request_id"] = "c5000000-0000-0000-0000-000000000002"
		payment["amount"] = "1"
		call("POST", "/purchases/"+id+"/payments", payment, owner, 409)
		payment["correction_version"] = "1"
		call("POST", "/purchases/"+id+"/payments", payment, owner, 409) // Cannot backdate corrected values.
		payment["paid_at"] = corrected["corrected_at"]
		call("POST", "/purchases/"+id+"/payments", payment, owner, 200)
		change["request_id"] = "c2000000-0000-0000-0000-000000000002"
		call("POST", "/purchases/"+id+"/corrections", body, owner, 409)
		body["version"] = "1"
		change["currency_code"] = "MMK"
		change["mmk_per_unit"] = "1"
		item["quantity"] = "1"
		item["unit_price_original"] = "100"
		item["discount_original"] = "0"
		item["tax_original"] = "0"
		credit := call("POST", "/purchases/"+id+"/corrections", body, owner, 200)
		if credit["outstanding_original"] != "-24930.0000" {
			t.Fatal("currency correction credit", credit)
		}
		today := time.Now().In(time.FixedZone("Yangon", 23400)).Format("2006-01-02")
		report, e := q.ReportPurchases(ctx, database.ReportPurchasesParams{StartOn: today, EndOn: today, PageSize: 100})
		if e != nil {
			t.Fatal(e)
		}
		var result map[string]any
		if e = json.Unmarshal(report, &result); e != nil {
			t.Fatal(e)
		}
		correctionTotal := new(big.Rat)
		correctionCount := 0
		for _, value := range result["rows"].([]any) {
			row := value.(map[string]any)
			if row["reference"] == "CORRECTION-PO" && strings.HasPrefix(row["event_type"].(string), "CORRECTION_") {
				amount, ok := new(big.Rat).SetString(row["amount_mmk"].(string))
				if !ok {
					t.Fatal("invalid report amount", row)
				}
				correctionTotal.Add(correctionTotal, amount)
				correctionCount++
			}
		}
		if correctionCount != 4 || correctionTotal.Cmp(big.NewRat(-249900, 1)) != 0 {
			t.Fatal("dated correction events", string(report))
		}
		historical := call("GET", "/purchases?q=CORRECTED-INV&currency=MMK", nil, owner, 200)
		if historical["total"] != float64(1) {
			t.Fatal("corrected search", historical)
		}
		if _, e := conn.Exec(ctx, `UPDATE app.purchase_corrections SET reason='erase' WHERE purchase_id=$1`, id); e == nil {
			t.Fatal("correction history editable")
		}
	})

}
