// Package safelog classifies failures without recording payloads or driver messages.
package safelog

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// Class returns only fixed labels, even for wrapped or unexpected errors.
func Class(err error) string {
	var db *pgconn.PgError
	switch {
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.As(err, &db):
		switch db.Code {
		case "23505":
			return "duplicate"
		case "23503", "23514":
			return "constraint"
		case "40001", "40P01":
			return "transaction_conflict"
		case "57014":
			return "query_canceled"
		}
		return "database"
	default:
		return "unexpected"
	}
}
