package httpserver

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/cipl-sheik/bugtracking-go"
)

// ReportErrorStatus reports HTTP 400-599 responses as BugTrack issues.
// A request that already captured an event is left unchanged.
func ReportErrorStatus(ctx context.Context, method, route string, status int) {
	if status < http.StatusBadRequest || status > 599 {
		return
	}
	if bugtrack.LastEventID(ctx) != "" {
		return
	}
	if method == "" {
		method = http.MethodGet
	}
	if route == "" {
		route = "/"
	}

	level := bugtrack.LevelWarning
	if status >= http.StatusInternalServerError {
		level = bugtrack.LevelError
	}

	if scope := bugtrack.ScopeFromContext(ctx); scope != nil {
		scope.SetTag("http.response.status_code", strconv.Itoa(status))
		scope.SetFingerprint([]string{method, route, strconv.Itoa(status)})
	}

	message := fmt.Sprintf("HTTP %d", status)
	if text := http.StatusText(status); text != "" {
		message = fmt.Sprintf("HTTP %d %s", status, text)
	}
	bugtrack.CaptureMessage(ctx, message, bugtrack.WithLevel(level))
}

// Nested reports whether ctx already belongs to an HTTP server span.
func Nested(ctx context.Context) bool {
	span := bugtrack.SpanFromContext(ctx)
	return span != nil && span.Op == "http.server"
}
