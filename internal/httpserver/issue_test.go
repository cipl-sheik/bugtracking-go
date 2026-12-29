package httpserver_test

import (
	"context"
	"net/http"
	"testing"

	"strconv"

	"github.com/cipl-sheik/bugtracking-go"
	"github.com/cipl-sheik/bugtracking-go/internal/bugtracktest"
	"github.com/cipl-sheik/bugtracking-go/internal/httpserver"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestReportErrorStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		status     int
		wantEvents int
		wantLevel  bugtrack.Level
		wantMsg    string
	}{
		{name: "ok", status: http.StatusOK, wantEvents: 0},
		{name: "unauthorized", status: http.StatusUnauthorized, wantEvents: 1, wantLevel: bugtrack.LevelWarning, wantMsg: "HTTP 401 Unauthorized"},
		{name: "forbidden", status: http.StatusForbidden, wantEvents: 1, wantLevel: bugtrack.LevelWarning, wantMsg: "HTTP 403 Forbidden"},
		{name: "not found", status: http.StatusNotFound, wantEvents: 1, wantLevel: bugtrack.LevelWarning, wantMsg: "HTTP 404 Not Found"},
		{name: "bad request", status: http.StatusBadRequest, wantEvents: 1, wantLevel: bugtrack.LevelWarning, wantMsg: "HTTP 400 Bad Request"},
		{name: "server error", status: http.StatusInternalServerError, wantEvents: 1, wantLevel: bugtrack.LevelError, wantMsg: "HTTP 500 Internal Server Error"},
		{name: "bad gateway", status: http.StatusBadGateway, wantEvents: 1, wantLevel: bugtrack.LevelError, wantMsg: "HTTP 502 Bad Gateway"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fixture := bugtracktest.NewFixture(t)
			ctx := fixture.NewContext(context.Background())
			httpserver.ReportErrorStatus(ctx, http.MethodGet, "/resource", tt.status)
			fixture.Flush()

			if diff := cmp.Diff(tt.wantEvents, len(fixture.Events())); diff != "" {
				t.Fatalf("event count mismatch (-want +got):\n%s", diff)
			}
			if tt.wantEvents == 0 {
				return
			}

			got := fixture.Events()[0]
			want := &bugtrack.Event{
				Level:       tt.wantLevel,
				Message:     tt.wantMsg,
				Fingerprint: []string{http.MethodGet, "/resource", strconv.Itoa(tt.status)},
				Tags:        map[string]string{"http.response.status_code": strconv.Itoa(tt.status)},
			}
			opts := cmp.Options{
				bugtracktest.DefaultEventCmpOpts,
				cmpopts.IgnoreFields(bugtrack.Event{}, "Tags"),
			}
			if diff := cmp.Diff(want, got, opts); diff != "" {
				t.Errorf("event mismatch (-want +got):\n%s", diff)
			}
			if got.Tags["http.response.status_code"] != strconv.Itoa(tt.status) {
				t.Errorf("status tag = %q, want %q", got.Tags["http.response.status_code"], strconv.Itoa(tt.status))
			}
		})
	}
}

func TestReportErrorStatusSkipsExistingEvent(t *testing.T) {
	t.Parallel()

	fixture := bugtracktest.NewFixture(t)
	ctx := fixture.NewContext(context.Background())
	bugtrack.CaptureMessage(ctx, "already reported")
	httpserver.ReportErrorStatus(ctx, http.MethodGet, "/resource", http.StatusUnauthorized)
	fixture.Flush()

	if diff := cmp.Diff(1, len(fixture.Events())); diff != "" {
		t.Fatalf("event count mismatch (-want +got):\n%s", diff)
	}
	if fixture.Events()[0].Message != "already reported" {
		t.Errorf("message = %q, want already reported", fixture.Events()[0].Message)
	}
}
