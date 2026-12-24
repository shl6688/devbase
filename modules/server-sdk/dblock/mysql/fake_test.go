package mysql

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"testing"
)

// fakeDriver is a minimal MySQL stand-in for the named-lock exchanges, so the
// package can be tested without a database. It keeps one session per driver
// connection and mimics MySQL's session-scoped locks: closing a session drops
// every lock that session holds.
type fakeDriver struct {
	mu         sync.Mutex
	holders    map[string]string // lock name -> session id
	nextID     int
	closed     int
	waitSeen   []int64
	getErr     error
	getNull    bool
	releaseErr error
	release    sql.NullInt64
	override   bool
}

func newFakeDriver() *fakeDriver {
	return &fakeDriver{
		holders: make(map[string]string),
		release: sql.NullInt64{Int64: 1, Valid: true},
	}
}

func (d *fakeDriver) Open(string) (driver.Conn, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.nextID++
	return &fakeConn{driver: d, id: fmt.Sprintf("s%d", d.nextID)}, nil
}

func (d *fakeDriver) setGetError(err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.getErr = err
}

func (d *fakeDriver) setGetNull() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.getNull = true
}

func (d *fakeDriver) setReleaseResult(v sql.NullInt64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.release = v
	d.override = true
}

func (d *fakeDriver) setReleaseError(err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.releaseErr = err
}

func (d *fakeDriver) state() (closed int, waits []int64, holders int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.closed, append([]int64(nil), d.waitSeen...), len(d.holders)
}

type fakeConn struct {
	driver *fakeDriver
	id     string
	closed bool
}

func (c *fakeConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("fake: Prepare is not supported")
}

func (c *fakeConn) Begin() (driver.Tx, error) {
	return nil, errors.New("fake: Begin is not supported")
}

func (c *fakeConn) Close() error {
	d := c.driver
	d.mu.Lock()
	defer d.mu.Unlock()
	if c.closed {
		return nil
	}
	c.closed = true
	d.closed++
	for name, holder := range d.holders {
		if holder == c.id {
			delete(d.holders, name)
		}
	}
	return nil
}

func (c *fakeConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	d := c.driver
	d.mu.Lock()
	defer d.mu.Unlock()

	switch query {
	case getLockQuery:
		if d.getErr != nil {
			return nil, d.getErr
		}
		if d.getNull {
			return &fakeRows{}, nil
		}
		if len(args) != 2 {
			return nil, fmt.Errorf("fake: GET_LOCK got %d args, want 2", len(args))
		}
		name, ok := args[0].Value.(string)
		if !ok {
			return nil, fmt.Errorf("fake: GET_LOCK name is %T, want string", args[0].Value)
		}
		wait, ok := args[1].Value.(int64)
		if !ok {
			return nil, fmt.Errorf("fake: GET_LOCK wait is %T, want int64", args[1].Value)
		}
		d.waitSeen = append(d.waitSeen, wait)
		if _, held := d.holders[name]; held {
			return &fakeRows{value: int64(0)}, nil
		}
		d.holders[name] = c.id
		return &fakeRows{value: int64(1)}, nil

	case releaseLockQuery:
		if d.releaseErr != nil {
			return nil, d.releaseErr
		}
		if len(args) != 1 {
			return nil, fmt.Errorf("fake: RELEASE_LOCK got %d args, want 1", len(args))
		}
		name, ok := args[0].Value.(string)
		if !ok {
			return nil, fmt.Errorf("fake: RELEASE_LOCK name is %T, want string", args[0].Value)
		}
		if d.override {
			if d.release.Valid && d.release.Int64 == 1 {
				delete(d.holders, name)
			}
			if !d.release.Valid {
				return &fakeRows{}, nil
			}
			return &fakeRows{value: d.release.Int64}, nil
		}
		holder, held := d.holders[name]
		switch {
		case !held:
			return &fakeRows{}, nil
		case holder != c.id:
			return &fakeRows{value: int64(0)}, nil
		default:
			delete(d.holders, name)
			return &fakeRows{value: int64(1)}, nil
		}

	default:
		return nil, fmt.Errorf("fake: unsupported query %q", query)
	}
}

type fakeRows struct {
	value  driver.Value
	served bool
}

func (r *fakeRows) Columns() []string { return []string{"value"} }
func (r *fakeRows) Close() error      { return nil }

func (r *fakeRows) Next(dest []driver.Value) error {
	if r.served {
		return io.EOF
	}
	r.served = true
	dest[0] = r.value
	return nil
}

var fakeDriverSeq atomic.Int64

func openFake(t *testing.T) (*sql.DB, *fakeDriver) {
	t.Helper()
	fake := newFakeDriver()
	name := fmt.Sprintf("dblock-mysql-fake-%d", fakeDriverSeq.Add(1))
	sql.Register(name, fake)
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, fake
}
