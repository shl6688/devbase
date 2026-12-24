package migrations

import (
	"strings"
	"testing"
)

func TestResolve(t *testing.T) {
	tests := []struct {
		name    string
		dsn     string
		kind    Kind
		want    string
		wantErr string
	}{
		{
			name: "native mysql dsn",
			dsn:  "devbase:secret@tcp(127.0.0.1:3306)/devbase?parseTime=true",
			kind: MySQL,
			want: "devbase:secret@tcp(127.0.0.1:3306)/devbase?parseTime=true",
		},
		{
			name: "mysql url",
			dsn:  "mysql://devbase:secret@127.0.0.1:3306/devbase?charset=utf8mb4",
			kind: MySQL,
			want: "devbase:secret@tcp(127.0.0.1:3306)/devbase?charset=utf8mb4",
		},
		{
			name: "mysql url without port",
			dsn:  "mysql://devbase:secret@mysql/devbase",
			kind: MySQL,
			want: "devbase:secret@tcp(mysql:3306)/devbase",
		},
		{
			name: "sqlite bare path",
			dsn:  "data/devbase.db",
			kind: SQLite,
			want: "data/devbase.db",
		},
		{
			name: "sqlite path with pragma",
			dsn:  "devbase.db?_pragma=busy_timeout(5000)",
			kind: SQLite,
			want: "devbase.db?_pragma=busy_timeout(5000)",
		},
		{
			name: "sqlite file uri",
			dsn:  "file:devbase.db?mode=ro",
			kind: SQLite,
			want: "file:devbase.db?mode=ro",
		},
		{
			name: "sqlite scheme",
			dsn:  "sqlite:data/devbase.db",
			kind: SQLite,
			want: "data/devbase.db",
		},
		{
			name: "sqlite3 url keeps uri",
			dsn:  "sqlite3:///tmp/devbase.db?mode=ro",
			kind: SQLite,
			want: "file:/tmp/devbase.db?mode=ro",
		},
		{
			name: "sqlite url normalizes backslashes",
			dsn:  `sqlite://C:\data\devbase.db`,
			kind: SQLite,
			want: "file:C:/data/devbase.db",
		},
		{
			name: "file uri normalizes case and backslashes",
			dsn:  `FILE:C:\data\devbase.db`,
			kind: SQLite,
			want: "file:C:/data/devbase.db",
		},
		{
			name: "memory database",
			dsn:  ":memory:",
			kind: SQLite,
			want: ":memory:",
		},
		{
			name:    "unsupported scheme",
			dsn:     "postgres://devbase:secret@localhost/devbase",
			wantErr: "unsupported database scheme",
		},
		{
			name:    "empty dsn",
			dsn:     "  ",
			wantErr: "empty",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			kind, dsn, err := Resolve(test.dsn)
			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("Resolve(%q) error = %v, want %q", test.dsn, err, test.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Resolve(%q) error = %v", test.dsn, err)
			}
			if kind != test.kind || dsn != test.want {
				t.Fatalf("Resolve(%q) = (%q, %q), want (%q, %q)", test.dsn, kind, dsn, test.kind, test.want)
			}
		})
	}
}
