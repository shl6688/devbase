package service

import (
	"context"
	"errors"
	"testing"
	"time"

	eventsdao "github.com/shl6688/devbase/solutions/uba/server/dao"
)

type fakeDAO struct {
	overview eventsdao.Overview
	points   []eventsdao.Point
	items    []eventsdao.BreakdownItem
	active   int64
	events   []eventsdao.Event
	err      error

	lastFilter      eventsdao.EventsFilter
	lastMetric      string
	lastGranularity string
	lastDimension   string
	lastLimit       int
	lastName        string
	lastOffset      int
	lastSiteID      string
	lastSince       time.Time
	lastUntil       time.Time
}

func (f *fakeDAO) Overview(_ context.Context, filter eventsdao.EventsFilter) (eventsdao.Overview, error) {
	f.lastFilter = filter
	return f.overview, f.err
}

func (f *fakeDAO) Timeseries(_ context.Context, filter eventsdao.EventsFilter, metric, granularity string) ([]eventsdao.Point, error) {
	f.lastFilter = filter
	f.lastMetric = metric
	f.lastGranularity = granularity
	return f.points, f.err
}

func (f *fakeDAO) Breakdown(_ context.Context, filter eventsdao.EventsFilter, dimension string, limit int) ([]eventsdao.BreakdownItem, error) {
	f.lastFilter = filter
	f.lastDimension = dimension
	f.lastLimit = limit
	return f.items, f.err
}

func (f *fakeDAO) ActiveVisitors(_ context.Context, siteID string, since, until time.Time) (int64, error) {
	f.lastSiteID = siteID
	f.lastSince = since
	f.lastUntil = until
	return f.active, f.err
}

func (f *fakeDAO) Events(_ context.Context, filter eventsdao.EventsFilter, name string, limit, offset int) ([]eventsdao.Event, error) {
	f.lastFilter = filter
	f.lastName = name
	f.lastLimit = limit
	f.lastOffset = offset
	return f.events, f.err
}

func TestResolveRangeDefaultsAndBounds(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	service := NewAnalyticsService(&fakeDAO{})

	resolved, err := service.ResolveRange(" demo ", nil, nil, now)
	if err != nil {
		t.Fatalf("ResolveRange() error = %v", err)
	}
	if resolved.SiteID != "demo" {
		t.Fatalf("site = %q, want demo", resolved.SiteID)
	}
	if resolved.To.Sub(resolved.From) != DefaultRange || !resolved.To.Equal(now) {
		t.Fatalf("range = %v .. %v, want the default seven days ending at now", resolved.From, resolved.To)
	}

	from := now.Add(24 * time.Hour)
	if _, err := service.ResolveRange("", &from, &now, now); !errors.Is(err, ErrInvalidRange) {
		t.Fatalf("inverted range error = %v, want ErrInvalidRange", err)
	}

	longFrom := now.Add(-MaxRange - 24*time.Hour)
	if _, err := service.ResolveRange("", &longFrom, &now, now); !errors.Is(err, ErrRangeTooLong) {
		t.Fatalf("long range error = %v, want ErrRangeTooLong", err)
	}
}

func TestTimeseriesSelectsGranularityFromRange(t *testing.T) {
	tests := []struct {
		name     string
		span     time.Duration
		expected Granularity
	}{
		{"short range is hourly", 24 * time.Hour, GranularityHour},
		{"long range is daily", 10 * 24 * time.Hour, GranularityDay},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dao := &fakeDAO{}
			service := NewAnalyticsService(dao)
			to := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
			from := to.Add(-test.span)

			_, granularity, err := service.Timeseries(
				context.Background(),
				Range{From: from, To: to},
				MetricVisitors,
				"",
			)
			if err != nil {
				t.Fatalf("Timeseries() error = %v", err)
			}
			if granularity != test.expected || dao.lastGranularity != string(test.expected) {
				t.Fatalf("granularity = %q (dao %q), want %q", granularity, dao.lastGranularity, test.expected)
			}
		})
	}
}

func TestTimeseriesFillsSparseBuckets(t *testing.T) {
	from := time.Date(2026, 12, 1, 1, 0, 0, 0, time.UTC)
	to := from.Add(4 * time.Hour)
	dao := &fakeDAO{points: []eventsdao.Point{
		{Bucket: time.Date(2026, 12, 1, 2, 0, 0, 0, time.UTC), Value: 7},
	}}

	points, granularity, err := NewAnalyticsService(dao).Timeseries(
		context.Background(),
		Range{From: from, To: to},
		MetricPageviews,
		GranularityHour,
	)
	if err != nil {
		t.Fatalf("Timeseries() error = %v", err)
	}
	if granularity != GranularityHour {
		t.Fatalf("granularity = %q, want hour", granularity)
	}
	if len(points) != 4 {
		t.Fatalf("points = %d, want 4", len(points))
	}

	wantValues := []int64{0, 7, 0, 0}
	for index, point := range points {
		if point.Value != wantValues[index] {
			t.Fatalf("point %d = %d, want %d", index, point.Value, wantValues[index])
		}
	}
}

func TestTimeseriesValidation(t *testing.T) {
	service := NewAnalyticsService(&fakeDAO{})
	filter := Range{From: time.Now().Add(-time.Hour), To: time.Now()}

	if _, _, err := service.Timeseries(context.Background(), filter, "clicks", ""); !errors.Is(err, ErrInvalidMetric) {
		t.Fatalf("unknown metric error = %v, want ErrInvalidMetric", err)
	}
	if _, _, err := service.Timeseries(context.Background(), filter, MetricVisitors, "week"); !errors.Is(err, ErrInvalidGranularity) {
		t.Fatalf("unknown granularity error = %v, want ErrInvalidGranularity", err)
	}

	fine := Range{From: time.Now().AddDate(-1, 0, 0), To: time.Now()}
	if _, _, err := service.Timeseries(context.Background(), fine, MetricVisitors, GranularityHour); !errors.Is(err, ErrGranularityTooFine) {
		t.Fatalf("too-fine granularity error = %v, want ErrGranularityTooFine", err)
	}
}

func TestBreakdownValidation(t *testing.T) {
	service := NewAnalyticsService(&fakeDAO{})
	filter := Range{From: time.Now().Add(-time.Hour), To: time.Now()}

	if _, err := service.Breakdown(context.Background(), filter, "screen", 10); !errors.Is(err, ErrInvalidDimension) {
		t.Fatalf("unknown dimension error = %v, want ErrInvalidDimension", err)
	}
	if _, err := service.Breakdown(context.Background(), filter, DimensionPage, 0); !errors.Is(err, ErrInvalidLimit) {
		t.Fatalf("zero limit error = %v, want ErrInvalidLimit", err)
	}
	if _, err := service.Breakdown(context.Background(), filter, DimensionPage, MaxBreakdownLimit+1); !errors.Is(err, ErrInvalidLimit) {
		t.Fatalf("oversized limit error = %v, want ErrInvalidLimit", err)
	}
}

func TestRealtimeValidationAndWindow(t *testing.T) {
	dao := &fakeDAO{active: 3}
	service := NewAnalyticsService(dao)
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)

	realtime, err := service.Realtime(context.Background(), " demo ", 5, now)
	if err != nil {
		t.Fatalf("Realtime() error = %v", err)
	}
	if realtime.ActiveVisitors != 3 || realtime.WindowMinutes != 5 {
		t.Fatalf("realtime = %+v, want 3 visitors over 5 minutes", realtime)
	}
	if dao.lastSince.Sub(now) != -5*time.Minute || dao.lastSiteID != "demo" {
		t.Fatalf("window = %v (site %q), want five minutes before now for demo", dao.lastSince.Sub(now), dao.lastSiteID)
	}

	for _, window := range []int{0, MaxWindowMinutes + 1} {
		if _, err := service.Realtime(context.Background(), "", window, now); !errors.Is(err, ErrInvalidWindow) {
			t.Fatalf("window %d error = %v, want ErrInvalidWindow", window, err)
		}
	}
}

func TestEventsValidation(t *testing.T) {
	service := NewAnalyticsService(&fakeDAO{})
	filter := Range{From: time.Now().Add(-time.Hour), To: time.Now()}

	for _, limit := range []int{0, MaxEventLimit + 1} {
		if _, err := service.Events(context.Background(), filter, "", limit, 0); !errors.Is(err, ErrInvalidLimit) {
			t.Fatalf("limit %d error = %v, want ErrInvalidLimit", limit, err)
		}
	}
	if _, err := service.Events(context.Background(), filter, "", 10, -1); !errors.Is(err, ErrInvalidOffset) {
		t.Fatalf("negative offset error = %v, want ErrInvalidOffset", err)
	}

	dao := &fakeDAO{}
	if _, err := NewAnalyticsService(dao).Events(context.Background(), filter, " signup ", 10, 2); err != nil {
		t.Fatalf("Events() error = %v", err)
	}
	if dao.lastName != "signup" || dao.lastLimit != 10 || dao.lastOffset != 2 {
		t.Fatalf("dao args = %q/%d/%d, want signup/10/2", dao.lastName, dao.lastLimit, dao.lastOffset)
	}
}
