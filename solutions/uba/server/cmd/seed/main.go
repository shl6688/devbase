// Command seed fills the UBA demo wide table with synthetic traffic so the
// read-only API has something to serve.
//
//	go -C solutions/uba/server run ./cmd/seed -dsn clickhouse://127.0.0.1:9000 -days 30
package main

import (
	"context"
	crand "crypto/rand"
	"database/sql"
	"encoding/hex"
	"flag"
	"fmt"
	"log/slog"
	mathrand "math/rand/v2"
	"os"
	"os/signal"
	"syscall"
	"time"

	// Registers the "clickhouse" database/sql driver.
	_ "github.com/ClickHouse/clickhouse-go/v2"

	ubamigrations "github.com/shl6688/devbase/solutions/uba/server/migrations"
)

const insertSQL = `INSERT INTO uba.events (
    event_id, site_id, visitor_id, session_id, event_type, event_name, ts,
    url_path, url_query, page_title, referrer_domain, utm_source, utm_medium,
    utm_campaign, browser, os, device, screen, language, country, region, city
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

type page struct {
	path  string
	title string
}

type client struct {
	browser string
	os      string
	device  string
	screen  string
}

type geo struct {
	country  string
	region   string
	city     string
	language string
}

var pages = []page{
	{"/", "首页"},
	{"/pricing", "价格"},
	{"/docs", "文档"},
	{"/docs/getting-started", "快速开始"},
	{"/blog/clickhouse-uba", "用 ClickHouse 做用户行为分析"},
	{"/changelog", "更新日志"},
	{"/signup", "注册"},
}

var clients = []client{
	{"Chrome", "Windows", "desktop", "1920x1080"},
	{"Edge", "Windows", "desktop", "2560x1440"},
	{"Safari", "macOS", "desktop", "1440x900"},
	{"Firefox", "Linux", "desktop", "1920x1080"},
	{"Safari", "iOS", "mobile", "390x844"},
	{"Chrome", "Android", "mobile", "412x915"},
	{"Safari", "iOS", "tablet", "820x1180"},
}

var geos = []geo{
	{"CN", "Beijing", "Beijing", "zh-CN"},
	{"CN", "Shanghai", "Shanghai", "zh-CN"},
	{"CN", "Guangdong", "Shenzhen", "zh-CN"},
	{"US", "California", "San Francisco", "en-US"},
	{"DE", "Berlin", "Berlin", "de-DE"},
	{"JP", "Tokyo", "Tokyo", "ja-JP"},
	{"SG", "Singapore", "Singapore", "en-SG"},
}

var referrers = []string{"", "google.com", "baidu.com", "bing.com", "twitter.com", "github.com", "news.ycombinator.com"}

var eventNames = []string{"cta_click", "signup", "purchase", "download"}

var eventWeights = []int{35, 30, 15, 20}

var hourWeights = []int{2, 1, 1, 1, 1, 2, 4, 7, 9, 9, 8, 8, 7, 7, 7, 8, 9, 9, 8, 7, 6, 5, 4, 3}

type eventRow struct {
	eventID   string
	siteID    string
	visitorID string
	sessionID string
	eventType string
	eventName string
	ts        time.Time
	path      string
	query     string
	title     string
	referrer  string
	source    string
	medium    string
	campaign  string
	browser   string
	os        string
	device    string
	screen    string
	language  string
	country   string
	region    string
	city      string
}

func (e eventRow) args() []any {
	return []any{
		e.eventID, e.siteID, e.visitorID, e.sessionID, e.eventType, e.eventName, e.ts,
		e.path, e.query, e.title, e.referrer, e.source, e.medium, e.campaign,
		e.browser, e.os, e.device, e.screen, e.language, e.country, e.region, e.city,
	}
}

func main() {
	dsn := flag.String("dsn", envOrDefault("CLICKHOUSE_DSN", "clickhouse://127.0.0.1:9000"), "ClickHouse DSN")
	days := flag.Int("days", 30, "number of days to backfill, 1 to 365")
	site := flag.String("site", "demo", "site id written to every row")
	seed := flag.Uint64("seed", 42, "random seed, keeps runs reproducible")
	reset := flag.Bool("reset", false, "delete the site's existing rows before inserting")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	if *days < 1 || *days > 365 {
		logger.Error("days must be between 1 and 365")
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := ubamigrations.Run(ctx, *dsn); err != nil {
		logger.Error("apply migrations", "error", err)
		os.Exit(1)
	}

	db, err := sql.Open("clickhouse", *dsn)
	if err != nil {
		logger.Error("open clickhouse", "error", err)
		os.Exit(1)
	}
	defer func() { _ = db.Close() }()

	if err := db.PingContext(ctx); err != nil {
		logger.Error("ping clickhouse", "error", err)
		os.Exit(1)
	}

	if *reset {
		if _, err := db.ExecContext(ctx,
			"ALTER TABLE uba.events DELETE WHERE site_id = ? SETTINGS mutations_sync = 1", *site); err != nil {
			logger.Error("reset site rows", "site", *site, "error", err)
			os.Exit(1)
		}
		logger.Info("deleted existing rows", "site", *site)
	}

	rows := generate(*site, *days, *seed)
	sessions := make(map[string]struct{}, len(rows))
	for _, row := range rows {
		sessions[row.sessionID] = struct{}{}
	}

	if err := insert(ctx, db, rows); err != nil {
		logger.Error("insert demo events", "error", err)
		os.Exit(1)
	}

	logger.Info("seeded demo events",
		"site", *site,
		"days", *days,
		"events", len(rows),
		"sessions", len(sessions),
	)
}

func insert(ctx context.Context, db *sql.DB, rows []eventRow) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin batch: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	statement, err := tx.PrepareContext(ctx, insertSQL)
	if err != nil {
		return fmt.Errorf("prepare insert: %w", err)
	}
	defer func() { _ = statement.Close() }()

	for index, row := range rows {
		if _, err := statement.ExecContext(ctx, row.args()...); err != nil {
			return fmt.Errorf("insert event %d: %w", index, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit batch: %w", err)
	}

	return nil
}

func generate(siteID string, days int, seed uint64) []eventRow {
	r := mathrand.New(mathrand.NewPCG(seed, seed>>1))

	now := time.Now().UTC()
	start := now.AddDate(0, 0, -days)

	rows := make([]eventRow, 0, days*420)
	visitors := make([]string, 0, 512)

	for i := 0; i < days*120; i++ {
		ts := randomTimestamp(r, start, now)
		rows = append(rows, newSession(r, siteID, ts, now, &visitors)...)
	}

	// Keep the realtime panel populated: a few sessions in the trailing minutes.
	for i := 0; i < 5; i++ {
		ts := now.Add(-time.Duration(r.IntN(9*60)) * time.Second)
		rows = append(rows, newSession(r, siteID, ts, now, &visitors)...)
	}

	return rows
}

func newSession(r *mathrand.Rand, siteID string, started, end time.Time, visitors *[]string) []eventRow {
	visitorID := ""
	if len(*visitors) > 0 && r.Float64() < 0.4 {
		visitorID = (*visitors)[r.IntN(len(*visitors))]
	} else {
		visitorID = randomID(8)
		*visitors = append(*visitors, visitorID)
	}

	client := pick(r, clients)
	location := pick(r, geos)
	referrer := pick(r, referrers)
	source, medium, campaign := utmFor(r, referrer)

	sessionID := randomID(8)
	entry := r.IntN(len(pages))
	pageCount := 1 + weightedIndex(r, []int{40, 25, 15, 10, 10})

	rows := make([]eventRow, 0, pageCount+1)
	ts := started
	page := pages[entry]

	for i := 0; i < pageCount; i++ {
		current := pages[(entry+i)%len(pages)]
		page = current
		rows = append(rows, eventRow{
			eventID:   newUUID(),
			siteID:    siteID,
			visitorID: visitorID,
			sessionID: sessionID,
			eventType: "pageview",
			ts:        ts,
			path:      current.path,
			title:     current.title,
			referrer:  referrer,
			source:    source,
			medium:    medium,
			campaign:  campaign,
			browser:   client.browser,
			os:        client.os,
			device:    client.device,
			screen:    client.screen,
			language:  location.language,
			country:   location.country,
			region:    location.region,
			city:      location.city,
		})

		ts = ts.Add(time.Duration(20+r.IntN(160)) * time.Second)
		if ts.After(end) {
			ts = end
		}
	}

	if r.Float64() < 0.15 {
		rows = append(rows, eventRow{
			eventID:   newUUID(),
			siteID:    siteID,
			visitorID: visitorID,
			sessionID: sessionID,
			eventType: "event",
			eventName: eventNames[weightedIndex(r, eventWeights)],
			ts:        ts,
			path:      page.path,
			title:     page.title,
			referrer:  referrer,
			source:    source,
			medium:    medium,
			campaign:  campaign,
			browser:   client.browser,
			os:        client.os,
			device:    client.device,
			screen:    client.screen,
			language:  location.language,
			country:   location.country,
			region:    location.region,
			city:      location.city,
		})
	}

	return rows
}

func randomTimestamp(r *mathrand.Rand, start, end time.Time) time.Time {
	firstDay := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)
	today := time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, time.UTC)
	days := int(today.Sub(firstDay).Hours() / 24)
	day := firstDay.AddDate(0, 0, r.IntN(days+1))

	// Today is only partly elapsed, so sample inside the elapsed part instead
	// of clamping later hours onto the end of the range.
	if day.Equal(today) {
		elapsed := int64(end.Sub(day))
		if elapsed <= 0 {
			return end.Add(-time.Second)
		}

		return day.Add(time.Duration(r.Int64N(elapsed)))
	}

	hour := weightedIndex(r, hourWeights)
	return day.Add(time.Duration(hour) * time.Hour).
		Add(time.Duration(r.IntN(60)) * time.Minute).
		Add(time.Duration(r.IntN(60)) * time.Second)
}

func utmFor(r *mathrand.Rand, referrer string) (source, medium, campaign string) {
	switch referrer {
	case "twitter.com":
		return "twitter", "social", ""
	case "github.com":
		return "github", "social", ""
	case "news.ycombinator.com":
		return "hackernews", "social", ""
	case "":
		if r.Float64() < 0.2 {
			return "newsletter", "email", "launch"
		}
	}

	return "", "", ""
}

func pick[T any](r *mathrand.Rand, values []T) T {
	return values[r.IntN(len(values))]
}

func weightedIndex(r *mathrand.Rand, weights []int) int {
	total := 0
	for _, weight := range weights {
		total += weight
	}

	draw := r.IntN(total)
	for index, weight := range weights {
		if draw < weight {
			return index
		}
		draw -= weight
	}

	return len(weights) - 1
}

func randomID(size int) string {
	buffer := make([]byte, size)
	if _, err := crand.Read(buffer); err != nil {
		panic(err)
	}

	return hex.EncodeToString(buffer)
}

func newUUID() string {
	var b [16]byte
	if _, err := crand.Read(b[:]); err != nil {
		panic(err)
	}

	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
