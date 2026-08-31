// Package health performs the database connectivity check.
package health

import (
	"context"
	"database/sql"
	"time"
)

// Check pings the database and returns the round-trip latency.
// It returns a non-nil error when the connection cannot be established.
func Check(ctx context.Context, db *sql.DB) (time.Duration, error) {
	start := time.Now()
	if err := db.PingContext(ctx); err != nil {
		return 0, err
	}
	return time.Since(start), nil
}
