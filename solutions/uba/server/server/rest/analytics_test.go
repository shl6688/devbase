package rest

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	analyticsapi "github.com/shl6688/devbase/solutions/uba/server/api/rest/analytics"
	eventsdao "github.com/shl6688/devbase/solutions/uba/server/dao"
	analyticsservice "github.com/shl6688/devbase/solutions/uba/server/service"
)

type fakeDAO struct {
	overview eventsdao.Overview
	points   []eventsdao.Point
	items    []eventsdao.BreakdownItem
	active   int64
	events   []eventsdao.Event
	err      error

	lastFilter    eventsdao.EventsFilter
	lastMetric    string
	lastGranule   string
	lastDimension string
	lastLimit     int
	lastName      string
	lastOffset    int
	lastSince     time.Time
}

func (f *fakeDAO) Overview(_ context.Context, filter eventsdao.EventsFilter) (eventsdao.Overview, error) {
	f.lastFilter = filter
	return f.overview, f.err
}

func (f *fakeDAO) Timeseries(_ context.Context, filter eventsdao.EventsFilter, metric, granularity string) ([]eventsdao.Point, error) {
	f.lastFilter = filter
	f.lastMetric = metric
	f.lastGranule = granularity
	return f.points, f.err
}

func (f *fakeDAO) Breakdown(_ context.Context, filter eventsdao.EventsFilter, dimension string, limit int) ([]eventsdao.BreakdownItem, error) {
	f.lastFilter = filter
	f.lastDimension = dimension
	f.lastLimit = limit
	return f.items, f.err
}

func (f *fakeDAO) ActiveVisitors(_ context.Context, _ string, since, _ time.Time) (int64, error) {
	f.lastSince = since
	return f.active, f.err
}

func (f *fakeDAO) Events(_ context.Context, filter eventsdao.EventsFilter, name string, limit, offset int) ([]eventsdao.Event, error) {
	f.lastFilter = filter
	f.lastName = name
	f.lastLimit = limit
	f.lastOffset = offset
	return f.events, f.err
}

func newTestRouter(t *testing.T, dao analyticsservice.EventsDAO) http.Handler {
	t.Helper()

	handler := NewAnalyticsHandler(analyticsservice.NewAnalyticsService(dao), slog.New(slog.DiscardHandler))
	router := chi.NewRouter()
	handler.RegisterRoutes(router)

	return router
}

func get(t *testing.T, router http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))

	return recorder
}

func decode[T any](t *testing.T, recorder *httptest.ResponseRecorder) T {
	t.Helper()

	var payload T
	if err := json.NewDecoder(recorder.Body).Decode(&payload); err != nil {
		t.Fatalf("decode body: %v (raw %s)", err, recorder.Body.String())
	}

	return payload
}

func parseTime(t *testing.T, value string) time.Time {
	t.Helper()

	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatalf("parse time %q: %v", value, err)
	}

	return parsed
}

func TestOverview(t *testing.T) {
	dao := &fakeDAO{overview: eventsdao.Overview{
		Visitors: 12, Sessions: 3, Pageviews: 20, Events: 1, BounceRate: 0.5, AvgSessionSeconds: 42,
	}}

	recorder := get(t, newTestRouter(t, dao),
		"/api/uba/v1/overview?siteId=demo&from=2026-12-01T00:00:00Z&to=2026-12-08T00:00:00Z")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body %s)", recorder.Code, http.StatusOK, recorder.Body.String())
	}

	payload := decode[analyticsapi.Overview](t, recorder)
	if payload.Visitors != 12 || payload.Sessions != 3 || payload.Pageviews != 20 || payload.Events != 1 {
		t.Fatalf("overview = %+v, want the DAO metrics", payload)
	}
	if !payload.Range.From.Equal(parseTime(t, "2026-12-01T00:00:00Z")) ||
		!payload.Range.To.Equal(parseTime(t, "2026-12-08T00:00:00Z")) {
		t.Fatalf("range = %+v, want the requested window", payload.Range)
	}
	if dao.lastFilter.SiteID != "demo" {
		t.Fatalf("site filter = %q, want demo", dao.lastFilter.SiteID)
	}
}

func TestOverviewDefaultsToLastSevenDays(t *testing.T) {
	dao := &fakeDAO{}
	if recorder := get(t, newTestRouter(t, dao), "/api/uba/v1/overview"); recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}

	if span := dao.lastFilter.To.Sub(dao.lastFilter.From); span != 7*24*time.Hour {
		t.Fatalf("default span = %v, want 168h", span)
	}
}

func TestOverviewRejectsBadRanges(t *testing.T) {
	router := newTestRouter(t, &fakeDAO{})

	inverted := get(t, router, "/api/uba/v1/overview?from=2026-12-08T00:00:00Z&to=2026-12-01T00:00:00Z")
	if inverted.Code != http.StatusBadRequest {
		t.Fatalf("inverted status = %d, want 400", inverted.Code)
	}
	if payload := decode[analyticsapi.ErrorResponse](t, inverted); payload.Error.Code != "InvalidArgument" {
		t.Fatalf("inverted code = %q, want InvalidArgument", payload.Error.Code)
	}

	tooLong := get(t, router, "/api/uba/v1/overview?from=2024-01-01T00:00:00Z&to=2026-01-01T00:00:00Z")
	if tooLong.Code != http.StatusBadRequest {
		t.Fatalf("long-range status = %d, want 400", tooLong.Code)
	}
}

func TestTimeseriesFillsBuckets(t *testing.T) {
	dao := &fakeDAO{points: []eventsdao.Point{
		{Bucket: parseTime(t, "2026-12-01T02:00:00Z"), Value: 5},
	}}

	recorder := get(t, newTestRouter(t, dao),
		"/api/uba/v1/timeseries?metric=pageviews&granularity=hour&from=2026-12-01T01:00:00Z&to=2026-12-01T05:00:00Z")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", recorder.Code, recorder.Body.String())
	}

	payload := decode[analyticsapi.Timeseries](t, recorder)
	if len(payload.Points) != 4 {
		t.Fatalf("points = %d, want 4", len(payload.Points))
	}
	wantValues := []int64{0, 5, 0, 0}
	for index, point := range payload.Points {
		if point.Value != wantValues[index] {
			t.Fatalf("point %d = %d, want %d", index, point.Value, wantValues[index])
		}
	}
	if payload.Granularity != analyticsapi.GranularityHour || payload.Metric != analyticsapi.MetricPageviews {
		t.Fatalf("meta = %+v, want hour/pageviews", payload)
	}
}

func TestTimeseriesRejections(t *testing.T) {
	router := newTestRouter(t, &fakeDAO{})

	unknown := get(t, router, "/api/uba/v1/timeseries?metric=clicks")
	if unknown.Code != http.StatusBadRequest {
		t.Fatalf("unknown metric status = %d, want 400", unknown.Code)
	}
	payload := decode[analyticsapi.ErrorResponse](t, unknown)
	if payload.Error.Details == nil || (*payload.Error.Details)[0].Target != "metric" {
		t.Fatalf("details = %+v, want target metric", payload.Error.Details)
	}

	fine := get(t, router, "/api/uba/v1/timeseries?metric=visitors&granularity=hour&from=2025-01-01T00:00:00Z&to=2026-01-01T00:00:00Z")
	if fine.Code != http.StatusBadRequest {
		t.Fatalf("too-fine status = %d, want 400", fine.Code)
	}
}

func TestBreakdownLimitsAndDimension(t *testing.T) {
	tests := []struct {
		name       string
		target     string
		wantStatus int
		wantLimit  int
	}{
		{"default", "/api/uba/v1/breakdown?dimension=page", http.StatusOK, 10},
		{"explicit", "/api/uba/v1/breakdown?dimension=page&limit=7", http.StatusOK, 7},
		{"zero", "/api/uba/v1/breakdown?dimension=page&limit=0", http.StatusBadRequest, 0},
		{"above maximum", "/api/uba/v1/breakdown?dimension=page&limit=101", http.StatusBadRequest, 0},
		{"unknown dimension", "/api/uba/v1/breakdown?dimension=screen", http.StatusBadRequest, 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dao := &fakeDAO{}
			recorder := get(t, newTestRouter(t, dao), test.target)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, test.wantStatus)
			}
			if test.wantStatus == http.StatusOK && dao.lastLimit != test.wantLimit {
				t.Fatalf("limit = %d, want %d", dao.lastLimit, test.wantLimit)
			}
		})
	}
}

func TestRealtime(t *testing.T) {
	dao := &fakeDAO{active: 4}
	recorder := get(t, newTestRouter(t, dao), "/api/uba/v1/realtime")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}

	payload := decode[analyticsapi.Realtime](t, recorder)
	if payload.WindowMinutes != 5 || payload.ActiveVisitors != 4 {
		t.Fatalf("realtime = %+v, want 5 minutes and 4 visitors", payload)
	}
	if window := time.Since(dao.lastSince); window < 4*time.Minute || window > 6*time.Minute {
		t.Fatalf("window = %v, want about five minutes", window)
	}

	outOfRange := get(t, newTestRouter(t, &fakeDAO{}), "/api/uba/v1/realtime?windowMinutes=61")
	if outOfRange.Code != http.StatusBadRequest {
		t.Fatalf("window overflow status = %d, want 400", outOfRange.Code)
	}
}

func TestListEventsPagingAndFilter(t *testing.T) {
	dao := &fakeDAO{events: []eventsdao.Event{{VisitorID: "v1", SessionID: "s1", Type: "event", Name: "signup"}}}
	recorder := get(t, newTestRouter(t, dao), "/api/uba/v1/events?limit=20&offset=5&name=signup")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}

	payload := decode[analyticsapi.EventList](t, recorder)
	if payload.Limit != 20 || payload.Offset != 5 || len(payload.Items) != 1 {
		t.Fatalf("list = %+v, want limit 20 offset 5 with one item", payload)
	}
	if dao.lastName != "signup" || dao.lastLimit != 20 || dao.lastOffset != 5 {
		t.Fatalf("dao args = %q/%d/%d, want signup/20/5", dao.lastName, dao.lastLimit, dao.lastOffset)
	}

	tooLarge := get(t, newTestRouter(t, &fakeDAO{}), "/api/uba/v1/events?limit=201")
	if tooLarge.Code != http.StatusBadRequest {
		t.Fatalf("limit overflow status = %d, want 400", tooLarge.Code)
	}
}

func TestMalformedTimeIsAnAPIError(t *testing.T) {
	recorder := get(t, newTestRouter(t, &fakeDAO{}), "/api/uba/v1/overview?from=yesterday")
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", recorder.Code)
	}

	payload := decode[analyticsapi.ErrorResponse](t, recorder)
	if payload.Error.Code != "InvalidArgument" {
		t.Fatalf("code = %q, want InvalidArgument", payload.Error.Code)
	}
	if payload.Error.Details == nil || (*payload.Error.Details)[0].Target != "from" {
		t.Fatalf("details = %+v, want target from", payload.Error.Details)
	}
}

func TestDAOErrorIsInternalError(t *testing.T) {
	recorder := get(t, newTestRouter(t, &fakeDAO{err: context.DeadlineExceeded}), "/api/uba/v1/overview")
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", recorder.Code)
	}

	payload := decode[analyticsapi.ErrorResponse](t, recorder)
	if payload.Error.Code != "InternalServerError" {
		t.Fatalf("code = %q, want InternalServerError", payload.Error.Code)
	}
}
