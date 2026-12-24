package clickhouse

import (
	"context"
	"strings"
	"testing"
)

func TestRunRejectsEmptyDSN(t *testing.T) {
	err := Run(context.Background(), "", nil)
	if err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("Run() error = %v, want empty dsn error", err)
	}
}
