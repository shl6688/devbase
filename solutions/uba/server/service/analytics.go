// Package service applies the UBA business rules.
package service

import (
	"context"
	"errors"
	"strings"
	"time"

	eventsdao "github.com/shl6688/devbase/solutions/uba/server/dao"
)

// Metric is one of the four headline series.
type Metric string

const (
	MetricVisitors  Metric = "visitors"
	MetricSessions  Metric = "sessions"
	MetricPageviews Metric = "pageviews"
	MetricEvents    Metric = "events"
)

// Valid reports whether m is a known metric.
func (m Metric) Valid() bool {
	switch m {
	case MetricVisitors, MetricSessions, MetricPageviews, MetricEvents:
		return true
	default:
		return false
	}
}

// Granularity is the timeseries bucket size.
type Granularity string

const (
	GranularityHour Granularity = "hour"
	GranularityDay  Granularity = "day"
)

// Valid reports whether g is a known granularity.
func (g Granularity) Valid() bool {
	switch g {
	case GranularityHour, GranularityDay:
		return true
	default:
		return false
	}
}

// Dimension is one breakdown axis.
type Dimension string

const (
	DimensionPage     Dimension = "page"
	DimensionReferrer Dimension = "referrer"
	DimensionSource   Dimension = "source"
	DimensionMedium   Dimension = "medium"
	DimensionCampaign Dimension = "campaign"
	DimensionBrowser  Dimension = "browser"
	DimensionOS       Dimension = "os"
	DimensionDevice   Dimension = "device"
	DimensionCountry  Dimension = "country"
	DimensionRegion   Dimension = "region"
	DimensionCity     Dimension = "city"
	DimensionLanguage Dimension = "language"
	DimensionEvent    Dimension = "event"
)

// Valid reports whether d is a known dimension.
func (d Dimension) Valid() bool {
	switch d {
	case DimensionPage, DimensionReferrer, DimensionSource, DimensionMedium,
		DimensionCampaign, DimensionBrowser, DimensionOS, DimensionDevice,
		DimensionCountry, DimensionRegion, DimensionCity, DimensionLanguage,
		DimensionEvent:
		return true
	default:
		return false
	}
}

var (
	// ErrInvalidRange is returned when from is not before to.
	ErrInvalidRange = errors.New("from must be before to")

	// ErrRangeTooLong is returned when the range exceeds MaxRange.
	ErrRangeTooLong = errors.New("range must not exceed 366 days")

	// ErrGranularityTooFine is returned when the range would need more than
	// MaxPoints buckets at the requested granularity.
	ErrGranularityTooFine = errors.New("range is too long for this granularity")

	// ErrInvalidMetric is returned for an unknown metric.
	ErrInvalidMetric = errors.New("unknown metric")

	// ErrInvalidGranularity is returned for an unknown granularity.
	ErrInvalidGranularity = errors.New("unknown granularity")

	// ErrInvalidDimension is returned for an unknown dimension.
	ErrInvalidDimension = errors.New("unknown dimension")

	// ErrInvalidLimit is returned when a page size is out of range.
	ErrInvalidLimit = errors.New("limit is out of range")

	// ErrInvalidOffset is returned when offset is negative.
	ErrInvalidOffset = errors.New("offset must not be negative")

	// ErrInvalidWindow is returned when the realtime window is out of range.
	ErrInvalidWindow = errors.New("windowMinutes is out of range")
)

const (
	// DefaultRange is the window used when the client sends no range.
	DefaultRange = 7 * 24 * time.Hour

	// MaxRange bounds a single query so one request cannot scan the whole table.
	MaxRange = 366 * 24 * time.Hour

	// MaxPoints bounds a zero-filled timeseries.
	MaxPoints = 5000

	// DefaultBreakdownLimit and MaxBreakdownLimit bound the TopN page.
	DefaultBreakdownLimit = 10
	MaxBreakdownLimit     = 100

	// DefaultEventLimit and MaxEventLimit bound the events page.
	DefaultEventLimit = 50
	MaxEventLimit     = 200

	// DefaultWindowMinutes and MaxWindowMinutes bound the realtime window.
	DefaultWindowMinutes = 5
	MaxWindowMinutes     = 60

	autoHourlyRange = 48 * time.Hour
)

// Range is a site filter plus the half-open time range [From, To).
type Range struct {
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

// Point is one zero-filled timeseries bucket.
type Point struct {
	Timestamp time.Time
	Value     int64
}

// BreakdownItem is one dimension value with its per-value metrics.
type BreakdownItem struct {
	Value     string
	Visitors  int64
	Sessions  int64
	Pageviews int64
}

// EventRow is one event served to clients.
type EventRow struct {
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

// Realtime is the trailing-window snapshot.
type Realtime struct {
	WindowMinutes  int
	ActiveVisitors int64
	Events         []EventRow
}

// EventsDAO is the data access surface the service needs.
type EventsDAO interface {
	Overview(ctx context.Context, filter eventsdao.EventsFilter) (eventsdao.Overview, error)
	Timeseries(ctx context.Context, filter eventsdao.EventsFilter, metric, granularity string) ([]eventsdao.Point, error)
	Breakdown(ctx context.Context, filter eventsdao.EventsFilter, dimension string, limit int) ([]eventsdao.BreakdownItem, error)
	ActiveVisitors(ctx context.Context, siteID string, since, until time.Time) (int64, error)
	Events(ctx context.Context, filter eventsdao.EventsFilter, name string, limit, offset int) ([]eventsdao.Event, error)
}

// AnalyticsService applies the analytics rules to the EventsDAO.
type AnalyticsService struct {
	dao EventsDAO
}

// NewAnalyticsService returns a service backed by dao.
func NewAnalyticsService(dao EventsDAO) *AnalyticsService {
	return &AnalyticsService{dao: dao}
}

// ResolveRange turns the optional transport parameters into a Range. A missing
// range means the last DefaultRange ending at now; from is inclusive and to is
// exclusive.
func (s *AnalyticsService) ResolveRange(siteID string, from, to *time.Time, now time.Time) (Range, error) {
	toTime := now.UTC()
	if to != nil {
		toTime = to.UTC()
	}

	fromTime := toTime.Add(-DefaultRange)
	if from != nil {
		fromTime = from.UTC()
	}

	if !fromTime.Before(toTime) {
		return Range{}, ErrInvalidRange
	}
	if toTime.Sub(fromTime) > MaxRange {
		return Range{}, ErrRangeTooLong
	}

	return Range{SiteID: strings.TrimSpace(siteID), From: fromTime, To: toTime}, nil
}

// Overview returns the headline metrics of the range.
func (s *AnalyticsService) Overview(ctx context.Context, filter Range) (Overview, error) {
	overview, err := s.dao.Overview(ctx, toEventsDAOFilter(filter))
	if err != nil {
		return Overview{}, err
	}

	return Overview{
		Visitors:          overview.Visitors,
		Sessions:          overview.Sessions,
		Pageviews:         overview.Pageviews,
		Events:            overview.Events,
		BounceRate:        overview.BounceRate,
		AvgSessionSeconds: overview.AvgSessionSeconds,
	}, nil
}

// Timeseries returns zero-filled points plus the granularity actually used.
// An empty granularity is chosen from the range: hourly up to two days, daily
// beyond that.
func (s *AnalyticsService) Timeseries(
	ctx context.Context,
	filter Range,
	metric Metric,
	granularity Granularity,
) ([]Point, Granularity, error) {
	if !metric.Valid() {
		return nil, "", ErrInvalidMetric
	}

	if granularity == "" {
		if filter.To.Sub(filter.From) <= autoHourlyRange {
			granularity = GranularityHour
		} else {
			granularity = GranularityDay
		}
	}
	if !granularity.Valid() {
		return nil, "", ErrInvalidGranularity
	}

	if filter.To.Sub(filter.From) > MaxPoints*stepFor(granularity) {
		return nil, "", ErrGranularityTooFine
	}

	raw, err := s.dao.Timeseries(ctx, toEventsDAOFilter(filter), string(metric), string(granularity))
	if err != nil {
		return nil, "", err
	}

	points, err := fillPoints(raw, filter.From, filter.To, granularity)
	if err != nil {
		return nil, "", err
	}

	return points, granularity, nil
}

// Breakdown returns the top dimension values, most visitors first.
func (s *AnalyticsService) Breakdown(ctx context.Context, filter Range, dimension Dimension, limit int) ([]BreakdownItem, error) {
	if !dimension.Valid() {
		return nil, ErrInvalidDimension
	}
	if limit < 1 || limit > MaxBreakdownLimit {
		return nil, ErrInvalidLimit
	}

	items, err := s.dao.Breakdown(ctx, toEventsDAOFilter(filter), string(dimension), limit)
	if err != nil {
		return nil, err
	}

	out := make([]BreakdownItem, 0, len(items))
	for _, item := range items {
		out = append(out, BreakdownItem{
			Value:     item.Value,
			Visitors:  item.Visitors,
			Sessions:  item.Sessions,
			Pageviews: item.Pageviews,
		})
	}

	return out, nil
}

// Realtime returns active visitors and the newest events inside the window.
func (s *AnalyticsService) Realtime(ctx context.Context, siteID string, windowMinutes int, now time.Time) (Realtime, error) {
	if windowMinutes < 1 || windowMinutes > MaxWindowMinutes {
		return Realtime{}, ErrInvalidWindow
	}

	site := strings.TrimSpace(siteID)
	until := now.UTC()
	since := until.Add(-time.Duration(windowMinutes) * time.Minute)

	active, err := s.dao.ActiveVisitors(ctx, site, since, until)
	if err != nil {
		return Realtime{}, err
	}

	rows, err := s.dao.Events(ctx, eventsdao.EventsFilter{SiteID: site, From: since, To: until}, "", 20, 0)
	if err != nil {
		return Realtime{}, err
	}

	return Realtime{
		WindowMinutes:  windowMinutes,
		ActiveVisitors: active,
		Events:         toEventRows(rows),
	}, nil
}

// Events returns one page of the newest events, optionally filtered by name.
func (s *AnalyticsService) Events(ctx context.Context, filter Range, name string, limit, offset int) ([]EventRow, error) {
	if limit < 1 || limit > MaxEventLimit {
		return nil, ErrInvalidLimit
	}
	if offset < 0 {
		return nil, ErrInvalidOffset
	}

	rows, err := s.dao.Events(ctx, toEventsDAOFilter(filter), strings.TrimSpace(name), limit, offset)
	if err != nil {
		return nil, err
	}

	return toEventRows(rows), nil
}

func toEventsDAOFilter(filter Range) eventsdao.EventsFilter {
	return eventsdao.EventsFilter{SiteID: filter.SiteID, From: filter.From, To: filter.To}
}

func toEventRows(rows []eventsdao.Event) []EventRow {
	out := make([]EventRow, 0, len(rows))
	for _, row := range rows {
		out = append(out, EventRow{
			Timestamp:      row.Timestamp,
			VisitorID:      row.VisitorID,
			SessionID:      row.SessionID,
			Type:           row.Type,
			Name:           row.Name,
			URLPath:        row.URLPath,
			PageTitle:      row.PageTitle,
			ReferrerDomain: row.ReferrerDomain,
			Country:        row.Country,
			Browser:        row.Browser,
			OS:             row.OS,
			Device:         row.Device,
		})
	}

	return out
}

// fillPoints expands the sparse buckets returned by ClickHouse into one point
// per bucket, so clients can chart the range without guessing gaps.
func fillPoints(raw []eventsdao.Point, from, to time.Time, granularity Granularity) ([]Point, error) {
	step := stepFor(granularity)
	start := truncate(from, granularity)
	end := truncate(to.Add(-time.Nanosecond), granularity)

	count := int(end.Sub(start)/step) + 1
	if count > MaxPoints {
		return nil, ErrGranularityTooFine
	}

	values := make(map[time.Time]int64, len(raw))
	for _, point := range raw {
		values[truncate(point.Bucket, granularity)] = point.Value
	}

	filled := make([]Point, 0, count)
	for bucket := start; !bucket.After(end); bucket = bucket.Add(step) {
		filled = append(filled, Point{Timestamp: bucket, Value: values[bucket]})
	}

	return filled, nil
}

func stepFor(granularity Granularity) time.Duration {
	if granularity == GranularityDay {
		return 24 * time.Hour
	}

	return time.Hour
}

func truncate(t time.Time, granularity Granularity) time.Time {
	t = t.UTC()
	if granularity == GranularityDay {
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	}

	return t.Truncate(time.Hour)
}
