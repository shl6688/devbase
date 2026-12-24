package dao

import (
	"testing"
	"time"
)

func TestMetricExpression(t *testing.T) {
	tests := map[string]string{
		"visitors":  "uniqExact(visitor_id)",
		"sessions":  "uniqExact(session_id)",
		"pageviews": "countIf(event_type = 'pageview')",
		"events":    "countIf(event_type = 'event')",
	}

	for metric, want := range tests {
		got, err := metricExpression(metric)
		if err != nil {
			t.Fatalf("metricExpression(%q) error = %v", metric, err)
		}
		if got != want {
			t.Fatalf("metricExpression(%q) = %q, want %q", metric, got, want)
		}
	}

	if _, err := metricExpression("clicks"); err == nil {
		t.Fatal("metricExpression(clicks) succeeded, want error")
	}
}

func TestBucketExpression(t *testing.T) {
	hour, err := bucketExpression("hour")
	if err != nil || hour != "toStartOfHour(ts, 'UTC')" {
		t.Fatalf("hour bucket = %q, err = %v", hour, err)
	}

	day, err := bucketExpression("day")
	if err != nil || day != "toStartOfDay(ts, 'UTC')" {
		t.Fatalf("day bucket = %q, err = %v", day, err)
	}

	if _, err := bucketExpression("week"); err == nil {
		t.Fatal("bucketExpression(week) succeeded, want error")
	}
}

func TestDimensionExpression(t *testing.T) {
	tests := []struct {
		dimension  string
		expression string
		extra      string
	}{
		{"page", "url_path", ""},
		{"referrer", "referrer_domain", ""},
		{"event", "event_name", " AND event_type = 'event'"},
		{"city", "city", ""},
	}

	for _, test := range tests {
		expression, extra, err := dimensionExpression(test.dimension)
		if err != nil {
			t.Fatalf("dimensionExpression(%q) error = %v", test.dimension, err)
		}
		if expression != test.expression || extra != test.extra {
			t.Fatalf("dimensionExpression(%q) = %q / %q, want %q / %q",
				test.dimension, expression, extra, test.expression, test.extra)
		}
	}

	if _, _, err := dimensionExpression("screen"); err == nil {
		t.Fatal("dimensionExpression(screen) succeeded, want error")
	}
}

func TestWhereFor(t *testing.T) {
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(24 * time.Hour)

	where, args := whereFor(EventsFilter{From: from, To: to})
	if where != "ts >= ? AND ts < ?" || len(args) != 2 {
		t.Fatalf("site-less where = %q (%d args), want two time args", where, len(args))
	}

	where, args = whereFor(EventsFilter{SiteID: "demo", From: from, To: to})
	if where != "ts >= ? AND ts < ? AND site_id = ?" || len(args) != 3 {
		t.Fatalf("site where = %q (%d args), want time args plus site", where, len(args))
	}
	if args[2] != "demo" {
		t.Fatalf("site arg = %v, want demo", args[2])
	}
}
