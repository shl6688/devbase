// Package migrations resolves a database DSN to the dialect whose executor
// should run. The executors themselves live in the mysql, sqlite and
// clickhouse subpackages; Resolve covers DATABASE_DSN (MySQL or SQLite), while
// ClickHouse keeps its own CLICKHOUSE_DSN and executor.
package migrations

import (
	"fmt"
	"net"
	"net/url"
	"path/filepath"
	"strings"

	mysqldriver "github.com/go-sql-driver/mysql"
)

// Kind is the database dialect a DSN addresses.
type Kind string

const (
	// MySQL is the go-sql-driver/mysql dialect.
	MySQL Kind = "mysql"
	// SQLite is the modernc.org/sqlite dialect.
	SQLite Kind = "sqlite"
)

// Resolve returns the dialect addressed by dsn together with the DSN the
// corresponding driver expects.
//
// DATABASE_DSN is shared by both dialects, so the form decides: file:, sqlite:
// and sqlite3: DSNs and bare paths ending in .db/.db3/.sqlite/.sqlite3 are
// SQLite; mysql:// URLs and native MySQL DSNs are MySQL. Explicit
// sqlite:///sqlite3:// URLs keep SQLite URI parameters by becoming file: URIs.
func Resolve(dsn string) (Kind, string, error) {
	trimmed := strings.TrimSpace(dsn)
	if trimmed == "" {
		return "", "", fmt.Errorf("migrations: database dsn is empty")
	}

	lower := strings.ToLower(trimmed)
	switch {
	case strings.HasPrefix(lower, "sqlite://"):
		return SQLite, fileURI(trimmed[len("sqlite://"):]), nil
	case strings.HasPrefix(lower, "sqlite3://"):
		return SQLite, fileURI(trimmed[len("sqlite3://"):]), nil
	case strings.HasPrefix(lower, "sqlite:"):
		return SQLite, trimmed[len("sqlite:"):], nil
	case strings.HasPrefix(lower, "sqlite3:"):
		return SQLite, trimmed[len("sqlite3:"):], nil
	case strings.HasPrefix(lower, "file:"):
		return SQLite, fileURI(trimmed[len("file:"):]), nil
	case strings.HasPrefix(trimmed, ":memory:"):
		return SQLite, trimmed, nil
	case strings.HasPrefix(lower, "mysql://"):
		normalized, err := mysqlFromURL(trimmed)
		if err != nil {
			return "", "", err
		}
		return MySQL, normalized, nil
	}

	if scheme, ok := urlScheme(trimmed); ok {
		return "", "", fmt.Errorf("migrations: unsupported database scheme %q in DATABASE_DSN", scheme)
	}
	if isSQLitePath(trimmed) {
		return SQLite, trimmed, nil
	}
	return MySQL, trimmed, nil
}

// fileURI turns the path of a sqlite:// URL into a SQLite file: URI. URI paths
// use forward slashes, including on Windows.
func fileURI(path string) string {
	return "file:" + strings.ReplaceAll(path, `\`, "/")
}

// mysqlFromURL converts a mysql:// URL into the native go-sql-driver DSN.
func mysqlFromURL(dsn string) (string, error) {
	parsed, err := url.Parse(dsn)
	if err != nil {
		return "", fmt.Errorf("migrations: parse mysql url: %w", err)
	}
	if parsed.Host == "" {
		return "", fmt.Errorf("migrations: mysql url has no host")
	}

	cfg := mysqldriver.NewConfig()
	if parsed.User != nil {
		cfg.User = parsed.User.Username()
		if password, ok := parsed.User.Password(); ok {
			cfg.Passwd = password
		}
	}
	cfg.Net = "tcp"
	port := parsed.Port()
	if port == "" {
		port = "3306"
	}
	cfg.Addr = net.JoinHostPort(parsed.Hostname(), port)
	cfg.DBName = strings.TrimPrefix(parsed.Path, "/")
	if query := parsed.Query(); len(query) > 0 {
		cfg.Params = make(map[string]string, len(query))
		for key := range query {
			cfg.Params[key] = query.Get(key)
		}
	}
	return cfg.FormatDSN(), nil
}

// urlScheme reports the scheme of an explicit scheme:// DSN. Single-colon forms
// are not recognized because they are indistinguishable from Windows paths and
// MySQL user names.
func urlScheme(dsn string) (string, bool) {
	index := strings.Index(dsn, "://")
	if index <= 0 {
		return "", false
	}
	scheme := dsn[:index]
	for _, r := range scheme {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '+', r == '-', r == '.':
		default:
			return "", false
		}
	}
	return scheme, true
}

// isSQLitePath reports whether a scheme-less DSN looks like a SQLite file.
func isSQLitePath(dsn string) bool {
	// A MySQL DSN always names credentials; a SQLite path rarely contains '@'.
	if strings.Contains(dsn, "@") {
		return false
	}
	path := dsn
	if index := strings.IndexByte(path, '?'); index >= 0 {
		path = path[:index]
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".db", ".db3", ".sqlite", ".sqlite3":
		return true
	default:
		return false
	}
}
