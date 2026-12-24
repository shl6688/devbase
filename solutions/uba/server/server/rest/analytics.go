// Package rest implements the HTTP handlers of the UBA service.
package rest

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	apperr "github.com/shl6688/devbase/modules/server-sdk/errors"
	"github.com/shl6688/devbase/modules/server-sdk/httpx"
	analyticsapi "github.com/shl6688/devbase/solutions/uba/server/api/rest/analytics"
	analyticsservice "github.com/shl6688/devbase/solutions/uba/server/service"
)

// AnalyticsHandler implements the UBA API.
type AnalyticsHandler struct {
	service *analyticsservice.AnalyticsService
	logger  *slog.Logger
}

var _ analyticsapi.ServerInterface = (*AnalyticsHandler)(nil)

// NewAnalyticsHandler returns a handler for service. A nil logger defaults to
// slog.Default().
func NewAnalyticsHandler(service *analyticsservice.AnalyticsService, logger *slog.Logger) *AnalyticsHandler {
	if logger == nil {
		logger = slog.Default()
	}

	return &AnalyticsHandler{service: service, logger: logger}
}

// RegisterRoutes mounts /api/uba/v1/*.
func (h *AnalyticsHandler) RegisterRoutes(router chi.Router) {
	analyticsapi.HandlerWithOptions(h, analyticsapi.ChiServerOptions{
		BaseRouter: router,
		ErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) {
			var formatError *analyticsapi.InvalidParamFormatError
			if errors.As(err, &formatError) {
				httpx.WriteError(h.logger, w, apperr.InvalidArgument(formatError.ParamName, "invalid "+formatError.ParamName))
				return
			}

			httpx.WriteError(h.logger, w, apperr.InvalidArgument("query", "invalid query parameter"))
		},
	})
}

// GetOverview implements GET /api/uba/v1/overview.
func (h *AnalyticsHandler) GetOverview(w http.ResponseWriter, r *http.Request, params analyticsapi.GetOverviewParams) {
	filter, err := h.service.ResolveRange(deref(params.SiteId), params.From, params.To, time.Now().UTC())
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	overview, err := h.service.Overview(r.Context(), filter)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	httpx.WriteJSON(h.logger, w, http.StatusOK, analyticsapi.Overview{
		Range:             analyticsapi.TimeRange{From: filter.From, To: filter.To},
		Visitors:          overview.Visitors,
		Sessions:          overview.Sessions,
		Pageviews:         overview.Pageviews,
		Events:            overview.Events,
		BounceRate:        overview.BounceRate,
		AvgSessionSeconds: overview.AvgSessionSeconds,
	})
}

// GetTimeseries implements GET /api/uba/v1/timeseries.
func (h *AnalyticsHandler) GetTimeseries(w http.ResponseWriter, r *http.Request, params analyticsapi.GetTimeseriesParams) {
	filter, err := h.service.ResolveRange(deref(params.SiteId), params.From, params.To, time.Now().UTC())
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	points, granularity, err := h.service.Timeseries(
		r.Context(),
		filter,
		analyticsservice.Metric(params.Metric),
		analyticsservice.Granularity(derefGranularity(params.Granularity)),
	)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	httpx.WriteJSON(h.logger, w, http.StatusOK, analyticsapi.Timeseries{
		Metric:      params.Metric,
		Granularity: analyticsapi.Granularity(granularity),
		Points:      toAPIPoints(points),
	})
}

// GetBreakdown implements GET /api/uba/v1/breakdown.
func (h *AnalyticsHandler) GetBreakdown(w http.ResponseWriter, r *http.Request, params analyticsapi.GetBreakdownParams) {
	filter, err := h.service.ResolveRange(deref(params.SiteId), params.From, params.To, time.Now().UTC())
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	limit := analyticsservice.DefaultBreakdownLimit
	if params.Limit != nil {
		limit = *params.Limit
	}

	items, err := h.service.Breakdown(
		r.Context(),
		filter,
		analyticsservice.Dimension(params.Dimension),
		limit,
	)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	httpx.WriteJSON(h.logger, w, http.StatusOK, analyticsapi.Breakdown{
		Dimension: params.Dimension,
		Items:     toAPIBreakdownItems(items),
	})
}

// GetRealtime implements GET /api/uba/v1/realtime.
func (h *AnalyticsHandler) GetRealtime(w http.ResponseWriter, r *http.Request, params analyticsapi.GetRealtimeParams) {
	window := analyticsservice.DefaultWindowMinutes
	if params.WindowMinutes != nil {
		window = *params.WindowMinutes
	}

	realtime, err := h.service.Realtime(r.Context(), deref(params.SiteId), window, time.Now().UTC())
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	httpx.WriteJSON(h.logger, w, http.StatusOK, analyticsapi.Realtime{
		WindowMinutes:  realtime.WindowMinutes,
		ActiveVisitors: realtime.ActiveVisitors,
		Events:         toAPIEvents(realtime.Events),
	})
}

// ListEvents implements GET /api/uba/v1/events.
func (h *AnalyticsHandler) ListEvents(w http.ResponseWriter, r *http.Request, params analyticsapi.ListEventsParams) {
	filter, err := h.service.ResolveRange(deref(params.SiteId), params.From, params.To, time.Now().UTC())
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	limit := analyticsservice.DefaultEventLimit
	if params.Limit != nil {
		limit = *params.Limit
	}
	offset := 0
	if params.Offset != nil {
		offset = *params.Offset
	}

	rows, err := h.service.Events(r.Context(), filter, deref(params.Name), limit, offset)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	httpx.WriteJSON(h.logger, w, http.StatusOK, analyticsapi.EventList{
		Items:  toAPIEvents(rows),
		Limit:  limit,
		Offset: offset,
	})
}

func (h *AnalyticsHandler) writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, analyticsservice.ErrInvalidRange):
		httpx.WriteError(h.logger, w, apperr.InvalidArgument("from", err.Error()))
	case errors.Is(err, analyticsservice.ErrRangeTooLong):
		httpx.WriteError(h.logger, w, apperr.InvalidArgument("from", err.Error()))
	case errors.Is(err, analyticsservice.ErrGranularityTooFine):
		httpx.WriteError(h.logger, w, apperr.InvalidArgument("granularity", err.Error()))
	case errors.Is(err, analyticsservice.ErrInvalidMetric):
		httpx.WriteError(h.logger, w, apperr.InvalidArgument("metric", err.Error()))
	case errors.Is(err, analyticsservice.ErrInvalidGranularity):
		httpx.WriteError(h.logger, w, apperr.InvalidArgument("granularity", err.Error()))
	case errors.Is(err, analyticsservice.ErrInvalidDimension):
		httpx.WriteError(h.logger, w, apperr.InvalidArgument("dimension", err.Error()))
	case errors.Is(err, analyticsservice.ErrInvalidLimit):
		httpx.WriteError(h.logger, w, apperr.InvalidArgument("limit", err.Error()))
	case errors.Is(err, analyticsservice.ErrInvalidOffset):
		httpx.WriteError(h.logger, w, apperr.InvalidArgument("offset", err.Error()))
	case errors.Is(err, analyticsservice.ErrInvalidWindow):
		httpx.WriteError(h.logger, w, apperr.InvalidArgument("windowMinutes", err.Error()))
	default:
		httpx.WriteError(h.logger, w, apperr.InternalServerError(err))
	}
}

func deref(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

func derefGranularity(value *analyticsapi.Granularity) string {
	if value == nil {
		return ""
	}

	return string(*value)
}

func toAPIPoints(points []analyticsservice.Point) []analyticsapi.TimePoint {
	out := make([]analyticsapi.TimePoint, 0, len(points))
	for _, point := range points {
		out = append(out, analyticsapi.TimePoint{Timestamp: point.Timestamp, Value: point.Value})
	}

	return out
}

func toAPIBreakdownItems(items []analyticsservice.BreakdownItem) []analyticsapi.BreakdownItem {
	out := make([]analyticsapi.BreakdownItem, 0, len(items))
	for _, item := range items {
		out = append(out, analyticsapi.BreakdownItem{
			Value:     item.Value,
			Visitors:  item.Visitors,
			Sessions:  item.Sessions,
			Pageviews: item.Pageviews,
		})
	}

	return out
}

func toAPIEvents(rows []analyticsservice.EventRow) []analyticsapi.EventRow {
	out := make([]analyticsapi.EventRow, 0, len(rows))
	for _, row := range rows {
		out = append(out, analyticsapi.EventRow{
			Timestamp:      row.Timestamp,
			VisitorId:      row.VisitorID,
			SessionId:      row.SessionID,
			Type:           row.Type,
			Name:           row.Name,
			UrlPath:        row.URLPath,
			PageTitle:      row.PageTitle,
			ReferrerDomain: row.ReferrerDomain,
			Country:        row.Country,
			Browser:        row.Browser,
			Os:             row.OS,
			Device:         row.Device,
		})
	}

	return out
}
