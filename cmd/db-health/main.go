// Command db-health checks the health of a MySQL database connection.
//
// It reads connection settings from a JSON config file (default config.json),
// connects to MySQL, and reports the connection latency.
//
// Usage:
//
//	db-health [config-path]
//
// On success it prints "OK <latency>ms" to stdout and exits 0.
// On failure it prints an error to stderr and exits non-zero.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"

	_ "github.com/go-sql-driver/mysql"

	"github.com/mosizhu/db-monitor/internal/config"
	"github.com/mosizhu/db-monitor/internal/health"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	cfgPath := "config.json"
	if len(args) > 0 {
		cfgPath = args[0]
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		fmt.Fprintf(stderr, "db-health: %v\n", err)
		return 1
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?timeout=%s",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Database, cfg.Timeout)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		fmt.Fprintf(stderr, "db-health: %v\n", err)
		return 1
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()

	latency, err := health.Check(ctx, db)
	if err != nil {
		fmt.Fprintf(stderr, "db-health: connection failed: %v\n", err)
		return 1
	}

	fmt.Fprintf(stdout, "OK %dms\n", latency.Milliseconds())
	return 0
}
