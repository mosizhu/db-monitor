package health

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"
)

// fakeFailPing controls whether the fake driver's Ping returns an error.
var fakeFailPing bool

type fakeDriver struct{}

func (d *fakeDriver) Open(name string) (driver.Conn, error) {
	return &fakeConn{}, nil
}

type fakeConn struct{}

func (c *fakeConn) Prepare(query string) (driver.Stmt, error) { return nil, nil }
func (c *fakeConn) Close() error                              { return nil }
func (c *fakeConn) Begin() (driver.Tx, error)                 { return nil, nil }
func (c *fakeConn) Ping(ctx context.Context) error {
	if fakeFailPing {
		return errors.New("ping failed")
	}
	return nil
}

func init() {
	sql.Register("fake", &fakeDriver{})
}

func TestCheckSuccess(t *testing.T) {
	fakeFailPing = false
	db, err := sql.Open("fake", "")
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	defer db.Close()

	latency, err := Check(context.Background(), db)
	if err != nil {
		t.Fatalf("Check() error = %v, want nil", err)
	}
	if latency < 0 {
		t.Errorf("Check() latency = %v, want >= 0", latency)
	}
}

func TestCheckFailure(t *testing.T) {
	fakeFailPing = true
	db, err := sql.Open("fake", "")
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	defer db.Close()

	if _, err := Check(context.Background(), db); err == nil {
		t.Fatal("Check() error = nil, want error when ping fails")
	}
}
