package safelog

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestClass(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{errors.New("private input"), "unexpected"},
		{context.Canceled, "canceled"},
		{context.DeadlineExceeded, "timeout"},
		{&pgconn.PgError{Code: "23505", Message: "private input"}, "duplicate"},
		{&pgconn.PgError{Code: "40P01", Detail: "private input"}, "transaction_conflict"},
		{&pgconn.PgError{Code: "private input"}, "database"},
	} {
		if Class(fmt.Errorf("private input: %w", tc.err)) != tc.want {
			t.Errorf("expected safe class %s", tc.want)
		}
	}
}
