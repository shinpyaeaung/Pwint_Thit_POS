package testutil

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// CheckIntegrity runs the operator's read-only diagnostics against the completed
// business fixture. A failed statement or an empty result is never a pass.
func CheckIntegrity(t *testing.T, conn *pgx.Conn) {
	t.Helper()
	checkCounts(t, conn, false)
}

// CheckMissingCost verifies that the single deliberately uncosted test sale
// trips precisely the FIFO check. Call CheckIntegrity before injecting it.
func CheckMissingCost(t *testing.T, conn *pgx.Conn) {
	t.Helper()
	checkCounts(t, conn, true)
}

func checkCounts(t *testing.T, conn *pgx.Conn, missingCost bool) {
	t.Helper()
	if !strings.HasPrefix(conn.Config().Database, "pwint_test_") {
		t.Fatal("expected a disposable fixture")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	for _, name := range []string{"verify-integrity.sql", "verify-cost-layers.sql"} {
		data, err := os.ReadFile("../../../scripts/" + name)
		if err != nil {
			t.Fatal(err)
		}
		results, err := conn.PgConn().Exec(ctx, string(data)).ReadAll()
		if err != nil {
			t.Fatalf("%s failed: %v", name, err)
		}
		checks := 0
		for _, r := range results {
			if len(r.FieldDescriptions) == 0 {
				continue
			}
			if len(r.Rows) != 1 || len(r.Rows[0]) != 2 || string(r.FieldDescriptions[0].Name) != "check_name" || string(r.FieldDescriptions[1].Name) != "violations" {
				t.Fatalf("unexpected result in %s", name)
			}
			checks++
			row := r.Rows[0]
			want := "0"
			if missingCost && string(row[0]) == "posted_sale_fifo_quantity_mismatches" {
				want = "1"
				missingCost = false
			}
			if string(row[1]) != want {
				t.Errorf("%s: %s violations, expected %s", row[0], row[1], want)
			}
		}
		if checks != strings.Count(string(data), "AS violations") || checks == 0 || conn.PgConn().TxStatus() != 'I' {
			t.Fatalf("incomplete %s", name)
		}
		t.Logf("%s: %d checks", name, checks)
	}
	if missingCost {
		t.Fatal("missing FIFO diagnostic")
	}
}

// Register after Database so validation runs before the disposable database closes.
func ReconcileAfter(t *testing.T, conn *pgx.Conn) {
	t.Helper()
	t.Cleanup(func() {
		if !t.Failed() {
			CheckIntegrity(t, conn)
		}
	})
}
