// Package mysql provides MySQL named locks for mutual exclusion between
// service instances.
//
// A MySQL named lock belongs to the session that acquired it, so every held
// lock pins one *sql.Conn from the pool. Release frees the lock and returns the
// connection; a failed lock exchange poisons the connection instead, because
// the pool must never reuse a session whose lock state is unknown. Callers must
// release every lock: an unreleased lock keeps its connection pinned and blocks
// other sessions until the server drops that session.
//
// Only the standard library is used, so this package does not import a MySQL
// driver: pass a *sql.DB opened with any MySQL-compatible driver. MySQL and
// MariaDB expose the named-lock primitive; databases without an equivalent
// (ClickHouse, for example) are out of scope.
package mysql

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"math"
	"time"
)

const (
	// releaseTimeout bounds RELEASE_LOCK. Release deliberately does not use the
	// context that acquired the lock, because a deferred release usually runs
	// after that context has ended.
	releaseTimeout = 5 * time.Second

	getLockQuery     = `SELECT GET_LOCK(?, ?)`
	releaseLockQuery = `SELECT RELEASE_LOCK(?)`
)

// TryNamedLock takes the lock without waiting. A nil lock with a nil error
// means another session holds the name and the caller should skip this round.
func TryNamedLock(ctx context.Context, db *sql.DB, name string) (*NamedLock, error) {
	return acquire(ctx, db, name, 0)
}

// AcquireNamedLock takes the lock, waiting up to wait for the current holder to
// release it. MySQL counts the wait in whole seconds and rounds up, so any
// positive wait shorter than a second still waits one second. A nil lock with a
// nil error means the wait expired with the name held elsewhere.
func AcquireNamedLock(ctx context.Context, db *sql.DB, name string, wait time.Duration) (*NamedLock, error) {
	if wait < 0 {
		return nil, errors.New("mysql: lock wait must not be negative")
	}
	return acquire(ctx, db, name, int64(math.Ceil(wait.Seconds())))
}

func acquire(ctx context.Context, db *sql.DB, name string, waitSeconds int64) (*NamedLock, error) {
	if db == nil {
		return nil, errors.New("mysql: nil database")
	}
	if name == "" {
		return nil, errors.New("mysql: lock name is empty")
	}

	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, fmt.Errorf("mysql: get connection for lock %q: %w", name, err)
	}

	// GET_LOCK reports a timeout as 0 and a failed exchange as NULL, so both
	// the value and its validity have to be checked.
	var acquired sql.NullInt64
	if err := conn.QueryRowContext(ctx, getLockQuery, name, waitSeconds).Scan(&acquired); err != nil {
		discardConn(conn)
		return nil, fmt.Errorf("mysql: get lock %q: %w", name, err)
	}
	if !acquired.Valid {
		discardConn(conn)
		return nil, fmt.Errorf("mysql: get lock %q: server returned NULL", name)
	}
	if acquired.Int64 != 1 {
		// The session holds no lock, so the connection is still clean.
		_ = conn.Close()
		return nil, nil
	}
	return &NamedLock{conn: conn, name: name}, nil
}

// NamedLock is a held MySQL named lock.
type NamedLock struct {
	conn *sql.Conn
	name string
}

// Release frees the lock and returns its connection to the pool. Anything but
// a confirming 1 from RELEASE_LOCK poisons the connection, since the lock state
// is then unknown; closing the session also releases a lock this caller may
// still hold.
func (l *NamedLock) Release() error {
	ctx, cancel := context.WithTimeout(context.Background(), releaseTimeout)
	defer cancel()

	var released sql.NullInt64
	if err := l.conn.QueryRowContext(ctx, releaseLockQuery, l.name).Scan(&released); err != nil {
		discardConn(l.conn)
		return fmt.Errorf("mysql: release lock %q: %w", l.name, err)
	}
	if !released.Valid || released.Int64 != 1 {
		discardConn(l.conn)
		return fmt.Errorf("mysql: release lock %q: lock was not held by this session", l.name)
	}
	return l.conn.Close()
}

// discardConn marks the pooled connection bad before closing it, so it is never
// reused after a lock exchange left its state unknown.
func discardConn(conn *sql.Conn) {
	_ = conn.Raw(func(any) error { return driver.ErrBadConn })
	_ = conn.Close()
}
