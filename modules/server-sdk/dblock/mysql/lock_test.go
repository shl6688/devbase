package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestTryNamedLockAndRelease(t *testing.T) {
	db, fake := openFake(t)
	ctx := context.Background()

	lock, err := TryNamedLock(ctx, db, "nightly")
	if err != nil {
		t.Fatalf("TryNamedLock() error = %v", err)
	}
	if lock == nil {
		t.Fatal("TryNamedLock() = nil, want lock")
	}
	if got := db.Stats().InUse; got != 1 {
		t.Fatalf("InUse = %d, want 1 while the lock is held", got)
	}

	busy, err := TryNamedLock(ctx, db, "nightly")
	if err != nil {
		t.Fatalf("TryNamedLock() while held error = %v", err)
	}
	if busy != nil {
		t.Fatalf("TryNamedLock() while held = %v, want nil", busy)
	}

	if err := lock.Release(); err != nil {
		t.Fatalf("Release() error = %v", err)
	}
	if got := db.Stats().InUse; got != 0 {
		t.Fatalf("InUse = %d after Release(), want 0", got)
	}

	again, err := TryNamedLock(ctx, db, "nightly")
	if err != nil {
		t.Fatalf("TryNamedLock() after Release() error = %v", err)
	}
	if again == nil {
		t.Fatal("TryNamedLock() after Release() = nil, want lock")
	}
	if err := again.Release(); err != nil {
		t.Fatalf("Release() #2 error = %v", err)
	}

	closed, waits, _ := fake.state()
	if closed != 0 {
		t.Fatalf("driver connections closed = %d, want 0 after clean releases", closed)
	}
	if !slices.Equal(waits, []int64{0, 0, 0}) {
		t.Fatalf("GET_LOCK waits = %v, want three non-blocking calls", waits)
	}
}

func TestNamedLocksAreIndependentPerName(t *testing.T) {
	db, _ := openFake(t)
	ctx := context.Background()

	first, err := TryNamedLock(ctx, db, "team-a")
	if err != nil {
		t.Fatalf("TryNamedLock(team-a) error = %v", err)
	}
	second, err := TryNamedLock(ctx, db, "team-b")
	if err != nil {
		t.Fatalf("TryNamedLock(team-b) error = %v", err)
	}
	if first == nil || second == nil {
		t.Fatalf("locks = (%v, %v), want both non-nil", first, second)
	}
	if got := db.Stats().InUse; got != 2 {
		t.Fatalf("InUse = %d, want 2", got)
	}

	if err := first.Release(); err != nil {
		t.Fatalf("Release(team-a) error = %v", err)
	}
	if err := second.Release(); err != nil {
		t.Fatalf("Release(team-b) error = %v", err)
	}
}

func TestAcquireNamedLockWaitRoundsUp(t *testing.T) {
	db, fake := openFake(t)
	ctx := context.Background()

	cases := []struct {
		wait time.Duration
		want int64
	}{
		{0, 0},
		{time.Millisecond, 1},
		{1200 * time.Millisecond, 2},
		{2 * time.Second, 2},
	}
	for i, tc := range cases {
		name := fmt.Sprintf("wait-%d", i)
		lock, err := AcquireNamedLock(ctx, db, name, tc.wait)
		if err != nil {
			t.Fatalf("AcquireNamedLock(%v) error = %v", tc.wait, err)
		}
		if lock == nil {
			t.Fatalf("AcquireNamedLock(%v) = nil, want lock", tc.wait)
		}
		if err := lock.Release(); err != nil {
			t.Fatalf("Release() error = %v", err)
		}
	}

	_, waits, _ := fake.state()
	want := []int64{0, 1, 2, 2}
	if !slices.Equal(waits, want) {
		t.Fatalf("GET_LOCK waits = %v, want %v", waits, want)
	}
}

func TestAcquireNamedLockReportsBusy(t *testing.T) {
	db, fake := openFake(t)
	ctx := context.Background()

	held, err := TryNamedLock(ctx, db, "team")
	if err != nil || held == nil {
		t.Fatalf("TryNamedLock() = (%v, %v), want lock", held, err)
	}

	lock, err := AcquireNamedLock(ctx, db, "team", 30*time.Second)
	if err != nil {
		t.Fatalf("AcquireNamedLock() error = %v", err)
	}
	if lock != nil {
		t.Fatalf("AcquireNamedLock() = %v, want nil while held", lock)
	}

	_, waits, holders := fake.state()
	if len(waits) == 0 || waits[len(waits)-1] != 30 {
		t.Fatalf("GET_LOCK waits = %v, want the last wait to be 30s", waits)
	}
	if holders != 1 {
		t.Fatalf("fake holders = %d, want 1", holders)
	}

	if err := held.Release(); err != nil {
		t.Fatalf("Release() error = %v", err)
	}
}

func TestAcquireNamedLockRejectsNegativeWait(t *testing.T) {
	db, _ := openFake(t)
	if _, err := AcquireNamedLock(context.Background(), db, "name", -time.Second); err == nil {
		t.Fatal("AcquireNamedLock() error = nil, want negative wait error")
	}
}

func TestLockNameMustNotBeEmpty(t *testing.T) {
	db, _ := openFake(t)
	ctx := context.Background()

	if _, err := TryNamedLock(ctx, db, ""); err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("TryNamedLock(\"\") error = %v, want empty name error", err)
	}
	if _, err := AcquireNamedLock(ctx, db, "", time.Second); err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("AcquireNamedLock(\"\") error = %v, want empty name error", err)
	}
}

func TestNilDatabaseRejected(t *testing.T) {
	if _, err := TryNamedLock(context.Background(), nil, "name"); err == nil || !strings.Contains(err.Error(), "nil database") {
		t.Fatalf("TryNamedLock(nil db) error = %v, want nil database error", err)
	}
}

func TestCanceledContextReturnsBeforeConnecting(t *testing.T) {
	db, _ := openFake(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := TryNamedLock(ctx, db, "name")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("TryNamedLock(canceled ctx) error = %v, want context.Canceled", err)
	}
	if got := db.Stats().OpenConnections; got != 0 {
		t.Fatalf("OpenConnections = %d, want 0", got)
	}
}

func TestGetLockErrorDiscardsConnection(t *testing.T) {
	db, fake := openFake(t)
	fake.setGetError(errors.New("boom"))

	lock, err := TryNamedLock(context.Background(), db, "name")
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("TryNamedLock() error = %v, want boom", err)
	}
	if lock != nil {
		t.Fatalf("TryNamedLock() = %v, want nil", lock)
	}
	if got := db.Stats().InUse; got != 0 {
		t.Fatalf("InUse = %d, want 0 after a failed exchange", got)
	}
	if closed, _, _ := fake.state(); closed != 1 {
		t.Fatalf("driver connections closed = %d, want 1 after a failed exchange", closed)
	}
}

func TestNullGetLockResultIsError(t *testing.T) {
	db, fake := openFake(t)
	fake.setGetNull()

	lock, err := TryNamedLock(context.Background(), db, "name")
	if err == nil || !strings.Contains(err.Error(), "NULL") {
		t.Fatalf("TryNamedLock() error = %v, want NULL error", err)
	}
	if lock != nil {
		t.Fatalf("TryNamedLock() = %v, want nil", lock)
	}
	if closed, _, _ := fake.state(); closed != 1 {
		t.Fatalf("driver connections closed = %d, want 1 after a NULL result", closed)
	}
}

func TestReleaseFailureDiscardsConnection(t *testing.T) {
	db, fake := openFake(t)
	ctx := context.Background()

	lock, err := TryNamedLock(ctx, db, "name")
	if err != nil || lock == nil {
		t.Fatalf("TryNamedLock() = (%v, %v), want lock", lock, err)
	}

	fake.setReleaseResult(sql.NullInt64{Int64: 0, Valid: true})
	if err := lock.Release(); err == nil || !strings.Contains(err.Error(), "not held") {
		t.Fatalf("Release() error = %v, want not-held error", err)
	}
	if got := db.Stats().InUse; got != 0 {
		t.Fatalf("InUse = %d, want 0 after a failed release", got)
	}
	if closed, _, _ := fake.state(); closed != 1 {
		t.Fatalf("driver connections closed = %d, want 1 after a failed release", closed)
	}

	// Dropping the session released the lock, so the name is free again.
	again, err := TryNamedLock(ctx, db, "name")
	if err != nil || again == nil {
		t.Fatalf("TryNamedLock() after failed release = (%v, %v), want lock", again, err)
	}
	fake.setReleaseResult(sql.NullInt64{Int64: 1, Valid: true})
	if err := again.Release(); err != nil {
		t.Fatalf("Release() after failure error = %v", err)
	}
}

func TestReleaseErrorDiscardsConnection(t *testing.T) {
	db, fake := openFake(t)

	lock, err := TryNamedLock(context.Background(), db, "name")
	if err != nil || lock == nil {
		t.Fatalf("TryNamedLock() = (%v, %v), want lock", lock, err)
	}

	fake.setReleaseError(errors.New("connection lost"))
	if err := lock.Release(); err == nil || !strings.Contains(err.Error(), "connection lost") {
		t.Fatalf("Release() error = %v, want connection lost", err)
	}
	if got := db.Stats().InUse; got != 0 {
		t.Fatalf("InUse = %d, want 0 after a failed release", got)
	}
	if closed, _, _ := fake.state(); closed != 1 {
		t.Fatalf("driver connections closed = %d, want 1 after a failed release", closed)
	}
}
