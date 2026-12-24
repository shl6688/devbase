// Package dao is the ClickHouse data access layer of the UBA service.
package dao

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// table is the fully qualified demo wide table. The DSN does not name a
// database, so queries address the table by its qualified name.
const table = "uba.events"

// EventsFilter scopes a query to one site (empty means every site) and the half-open
// time range [From, To).
type EventsFilter struct {
	SiteID string
	From   time.Time
	To     time.Time
}

// Overview is the headline metric set of one range.
type Overview struct {
	Visitors          int64
	Sessions          int64
	Pageviews         int64
	Events            int64
	BounceRate        float64
	AvgSessionSeconds float64
}

// Point is one non-empty bucket; callers fill the gaps.
type Point struct {
	Bucket time.Time
	Value  int64
}

// BreakdownItem is one dimension value with its per-value metrics.
type BreakdownItem struct {
	Value     string
	Visitors  int64
	Sessions  int64
	Pageviews int64
}

// Event is one row of the wide table.
type Event struct {
	Timestamp      time.Time
	VisitorID      string
	SessionID      string
	Type           string
	Name           string
	URLPath        string
	PageTitle      string
	ReferrerDomain string
	Country        string
	Browser        string
	OS             string
	Device         string
}

// EventsDAO reads the wide event table.
type EventsDAO struct {
	db *sql.DB
}

// NewEventsDAO returns an events DAO backed by db.
func NewEventsDAO(db *sql.DB) *EventsDAO {
	return &EventsDAO{db: db}
}

// Overview returns the headline metrics of the range. Bounce rate and session
// duration are computed per session, so they need a second aggregation pass:
// a bounced session has exactly one pageview.
func (d *EventsDAO) Overview(ctx context.Context, filter EventsFilter) (Overview, error) {
	where, args := whereFor(filter)

	//nolint:gosec // G201: 表名是常量、WHERE 由白名单字段拼装，值一律走 args 占位符
	query := fmt.Sprintf(`
WITH base AS (
    SELECT visitor_id, session_id, event_type, ts
    FROM %s
    WHERE %s
),
per_session AS (
    SELECT
        session_id,
        countIf(event_type = 'pageview') AS pageviews,
        dateDiff('second', min(ts), max(ts)) AS seconds
    FROM base
    GROUP BY session_id
)
SELECT
    (SELECT uniqExact(visitor_id) FROM base) AS visitors,
    (SELECT count() FROM per_session) AS sessions,
    (SELECT sum(pageviews) FROM per_session) AS pageviews,
    (SELECT countIf(event_type = 'event') FROM base) AS events,
    (SELECT if(count() = 0, 0.0, countIf(pageviews = 1) / count()) FROM per_session) AS bounce_rate,
    (SELECT if(count() = 0, 0.0, avg(seconds)) FROM per_session) AS avg_session_seconds
`, table, where)

	var overview Overview
	err := d.db.QueryRowContext(ctx, query, args...).Scan(
		&overview.Visitors,
		&overview.Sessions,
		&overview.Pageviews,
		&overview.Events,
		&overview.BounceRate,
		&overview.AvgSessionSeconds,
	)
	if err != nil {
		return Overview{}, fmt.Errorf("uba: overview query: %w", err)
	}

	return overview, nil
}

// Timeseries returns one nonzero value per bucket; service fills the
// gaps. metric and granularity must be whitelisted values.
func (d *EventsDAO) Timeseries(ctx context.Context, filter EventsFilter, metric, granularity string) ([]Point, error) {
	expression, err := metricExpression(metric)
	if err != nil {
		return nil, err
	}

	bucket, err := bucketExpression(granularity)
	if err != nil {
		return nil, err
	}

	where, args := whereFor(filter)
	//nolint:gosec // G201: 表名是常量、列与 WHERE 由白名单函数拼装，值走 args 占位符
	query := fmt.Sprintf(
		"SELECT %s AS bucket, %s AS value FROM %s WHERE %s GROUP BY bucket ORDER BY bucket",
		bucket, expression, table, where,
	)

	rows, err := d.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("uba: timeseries query: %w", err)
	}
	defer func() { _ = rows.Close() }()

	points := make([]Point, 0, 64)
	for rows.Next() {
		var point Point
		if err := rows.Scan(&point.Bucket, &point.Value); err != nil {
			return nil, fmt.Errorf("uba: scan timeseries: %w", err)
		}
		point.Bucket = point.Bucket.UTC()
		points = append(points, point)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("uba: read timeseries: %w", err)
	}

	return points, nil
}

// Breakdown returns the top dimension values ordered by visitors.
func (d *EventsDAO) Breakdown(ctx context.Context, filter EventsFilter, dimension string, limit int) ([]BreakdownItem, error) {
	expression, extraCondition, err := dimensionExpression(dimension)
	if err != nil {
		return nil, err
	}

	where, args := whereFor(filter)
	where += " AND " + expression + " != ''" + extraCondition
	args = append(args, limit)

	//nolint:gosec // G201: 维度列与 WHERE 来自白名单，值走 args 占位符
	query := fmt.Sprintf(`
SELECT
    %s AS value,
    uniqExact(visitor_id) AS visitors,
    uniqExact(session_id) AS sessions,
    countIf(event_type = 'pageview') AS pageviews
FROM %s
WHERE %s
GROUP BY value
ORDER BY visitors DESC, pageviews DESC, value ASC
LIMIT ?
`, expression, table, where)

	rows, err := d.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("uba: breakdown query: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]BreakdownItem, 0, limit)
	for rows.Next() {
		var item BreakdownItem
		if err := rows.Scan(&item.Value, &item.Visitors, &item.Sessions, &item.Pageviews); err != nil {
			return nil, fmt.Errorf("uba: scan breakdown: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("uba: read breakdown: %w", err)
	}

	return items, nil
}

// ActiveVisitors counts distinct visitors seen in [since, until).
func (d *EventsDAO) ActiveVisitors(ctx context.Context, siteID string, since, until time.Time) (int64, error) {
	where := "ts >= ? AND ts < ?"
	args := []any{since.UTC(), until.UTC()}
	if siteID != "" {
		where += " AND site_id = ?"
		args = append(args, siteID)
	}

	var active int64
	query := "SELECT uniqExact(visitor_id) FROM " + table + " WHERE " + where
	if err := d.db.QueryRowContext(ctx, query, args...).Scan(&active); err != nil {
		return 0, fmt.Errorf("uba: active visitors query: %w", err)
	}

	return active, nil
}

// Events returns the newest events first.
func (d *EventsDAO) Events(ctx context.Context, filter EventsFilter, name string, limit, offset int) ([]Event, error) {
	where, args := whereFor(filter)
	if name != "" {
		where += " AND event_name = ?"
		args = append(args, name)
	}

	return d.queryEvents(ctx, where, args, limit, offset)
}

func (d *EventsDAO) queryEvents(ctx context.Context, where string, args []any, limit, offset int) ([]Event, error) {
	args = append(args, limit, offset)

	//nolint:gosec // G201: 表名是常量、WHERE 由白名单字段拼装，值走 args 占位符
	query := fmt.Sprintf(`
SELECT ts, visitor_id, session_id, event_type, event_name, url_path,
       page_title, referrer_domain, country, browser, os, device
FROM %s
WHERE %s
ORDER BY ts DESC
LIMIT ? OFFSET ?
`, table, where)

	rows, err := d.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("uba: events query: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]Event, 0, limit)
	for rows.Next() {
		var (
			item      Event
			timestamp time.Time
		)
		if err := rows.Scan(
			&timestamp,
			&item.VisitorID,
			&item.SessionID,
			&item.Type,
			&item.Name,
			&item.URLPath,
			&item.PageTitle,
			&item.ReferrerDomain,
			&item.Country,
			&item.Browser,
			&item.OS,
			&item.Device,
		); err != nil {
			return nil, fmt.Errorf("uba: scan event: %w", err)
		}
		item.Timestamp = timestamp.UTC()
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("uba: read events: %w", err)
	}

	return items, nil
}

func whereFor(filter EventsFilter) (string, []any) {
	where := "ts >= ? AND ts < ?"
	args := []any{filter.From.UTC(), filter.To.UTC()}
	if filter.SiteID != "" {
		where += " AND site_id = ?"
		args = append(args, filter.SiteID)
	}

	return where, args
}

func metricExpression(metric string) (string, error) {
	switch metric {
	case "visitors":
		return "uniqExact(visitor_id)", nil
	case "sessions":
		return "uniqExact(session_id)", nil
	case "pageviews":
		return "countIf(event_type = 'pageview')", nil
	case "events":
		return "countIf(event_type = 'event')", nil
	default:
		return "", fmt.Errorf("uba: unsupported metric %q", metric)
	}
}

func bucketExpression(granularity string) (string, error) {
	switch granularity {
	case "hour":
		return "toStartOfHour(ts, 'UTC')", nil
	case "day":
		return "toStartOfDay(ts, 'UTC')", nil
	default:
		return "", fmt.Errorf("uba: unsupported granularity %q", granularity)
	}
}

func dimensionExpression(dimension string) (expression, extraCondition string, err error) {
	switch dimension {
	case "page":
		return "url_path", "", nil
	case "referrer":
		return "referrer_domain", "", nil
	case "source":
		return "utm_source", "", nil
	case "medium":
		return "utm_medium", "", nil
	case "campaign":
		return "utm_campaign", "", nil
	case "browser":
		return "browser", "", nil
	case "os":
		return "os", "", nil
	case "device":
		return "device", "", nil
	case "country":
		return "country", "", nil
	case "region":
		return "region", "", nil
	case "city":
		return "city", "", nil
	case "language":
		return "language", "", nil
	case "event":
		return "event_name", " AND event_type = 'event'", nil
	default:
		return "", "", fmt.Errorf("uba: unsupported dimension %q", dimension)
	}
}
