package bugtrack_test

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/cipl-sheik/bugtracking-go"
	"github.com/cipl-sheik/bugtracking-go/attribute"
	"github.com/cipl-sheik/bugtracking-go/internal/bugtracktest"
	"github.com/cipl-sheik/bugtracking-go/protocol"
)

func TestEnvelopes(t *testing.T) {
	t.Parallel()
	got := map[string][]byte{}
	bugtracktest.Run(t, func(_ *testing.T, f *bugtracktest.Fixture) {
		ctx, scope := f.Context, f.Scope
		scope.SetTag("tag", "value")
		scope.SetUser(bugtrack.User{ID: "42", Data: map[string]string{"plan": "pro"}})
		scope.SetFingerprint([]string{"fingerprint"})
		scope.SetContext("custom", bugtrack.Context{"key": "value", "nested": map[string]any{"n": 1}})
		bugtrack.AddBreadcrumb(ctx, &bugtrack.Breadcrumb{Category: "auth", Message: "logged in", Data: map[string]any{"method": "sso"}})
		scope.AddAttachment(&bugtrack.Attachment{Filename: "log.txt", ContentType: "text/plain", Payload: []byte("attached")})
		request := httptest.NewRequest("GET", "http://example.com/orders/7?page=2", nil)
		request.Header.Set("User-Agent", "golden")
		scope.SetRequest(request)

		rootCtx, root := bugtrack.StartSpan(ctx, "GET /orders/:id",
			bugtrack.WithOpName("http.server"),
			bugtrack.WithTransactionSource(bugtrack.SourceRoute),
			bugtrack.WithSpanOrigin(bugtrack.SpanOriginStdLib),
		)
		root.SetTag("route", "orders")
		root.SetData("http.response.status_code", 200)
		root.Status = bugtrack.SpanStatusOK
		_, child := bugtrack.StartSpan(rootCtx, "SELECT 1", bugtrack.WithOpName("db.query"))
		child.SetTag("db", "primary")
		child.SetData("db.system", "postgresql")
		child.Status = bugtrack.SpanStatusOK
		child.Finish()
		event := bugtrack.NewEvent()
		event.Level = bugtrack.LevelError
		event.Message = "checkout failed"
		event.SetException(errors.New("boom"), 1)
		event.Exception[0].Stacktrace = &bugtrack.Stacktrace{Frames: []bugtrack.Frame{{Function: "checkout", Module: "shop", Filename: "shop.go", Lineno: 7, InApp: true}}}
		bugtrack.CaptureEvent(rootCtx, event)
		root.Finish()

		bugtrack.CaptureCheckIn(ctx,
			&bugtrack.CheckIn{MonitorSlug: "nightly", Status: bugtrack.CheckInStatusOK, Duration: 2 * time.Second},
			&bugtrack.MonitorConfig{Schedule: bugtrack.CrontabSchedule("0 3 * * *"), CheckInMargin: 5, MaxRuntime: 30, Timezone: "UTC", FailureIssueThreshold: 2, RecoveryThreshold: 1},
		)
		bugtrack.NewLogger(ctx).Info().String("key", "value").Emitf("hello %s", "world")
		bugtrack.NewMeter(ctx).Count("orders", 1, bugtrack.WithUnit("order"), bugtrack.WithAttributes(attribute.String("key", "value")))

		f.Flush()
		for _, envelope := range f.Envelopes() {
			got[string(envelope.Items[0].Header.Type)] = envelopeJSON(envelope)
		}
	}, bugtracktest.WithClientOptions(bugtrack.ClientOptions{
		Release:          "app@1.0.0",
		Environment:      "test",
		ServerName:       "golden",
		TracesSampleRate: new(1.0),
		// The device, runtime and module lists differ per machine.
		Integrations: func(integrations []bugtrack.Integration) []bugtrack.Integration {
			return slices.DeleteFunc(integrations, func(integration bugtrack.Integration) bool {
				return integration.Name() == "Environment" || integration.Name() == "Modules"
			})
		},
	}))

	for _, kind := range []string{"event", "transaction", "check_in", "log", "trace_metric"} {
		t.Run(kind, func(t *testing.T) {
			path := filepath.Join("testdata", "envelope", kind+".json")
			if flag.Lookup("update").Value.String() == "true" {
				bugtrack.WriteGoldenFile(t, path, got[kind])
			}
			want := bugtrack.ReadOrGenerateGoldenFile(t, path, got[kind])
			if diff := cmp.Diff(want, string(got[kind])); diff != "" {
				t.Errorf("envelope mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func envelopeJSON(envelope *protocol.Envelope) []byte {
	items := make([]map[string]any, len(envelope.Items))
	for i, item := range envelope.Items {
		var payload any = string(item.Payload)
		if item.Header.Type != protocol.EnvelopeItemTypeAttachment {
			payload = json.RawMessage(item.Payload)
		}
		items[i] = map[string]any{"header": item.Header, "payload": payload}
	}
	encoded, err := json.Marshal(map[string]any{"header": envelope.Header, "items": items})
	if err != nil {
		panic(err)
	}
	var decoded any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		panic(err)
	}
	maskVolatile(decoded)
	encoded, err = json.MarshalIndent(decoded, "", "  ")
	if err != nil {
		panic(err)
	}
	return append(encoded, '\n')
}

// volatile lists the JSON keys whose values differ between runs, machines or
// releases. Goldens record them as present, without their values.
var volatile = []string{
	"timestamp", "start_timestamp", "sent_at",
	"event_id", "trace_id", "span_id", "parent_span_id", "check_in_id",
	"length", "version", "bugtrack.sdk.version", "sample_rand",
}

func maskVolatile(value any) {
	switch value := value.(type) {
	case map[string]any:
		for _, key := range volatile {
			if _, ok := value[key]; ok {
				value[key] = "volatile"
			}
		}
		for _, child := range value {
			maskVolatile(child)
		}
	case []any:
		for _, child := range value {
			maskVolatile(child)
		}
	}
}

type panicsOnMarshal struct{}

func (panicsOnMarshal) MarshalJSON() ([]byte, error) { panic("marshal") }

func TestCaptureWithUnencodableValue(t *testing.T) {
	t.Parallel()
	loop := map[string]any{}
	loop["loop"] = loop
	tests := []struct {
		name  string
		value any
	}{
		{"not a number", math.NaN()},
		{"marshaler that panics", panicsOnMarshal{}},
		{"map that contains itself", loop},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			bugtracktest.Run(t, func(t *testing.T, f *bugtracktest.Fixture) {
				f.Scope.SetContext("custom", bugtrack.Context{"bad": tt.value, "good": struct{ Value string }{"kept"}})
				bugtrack.CaptureMessage(f.Context, "message")
				f.Flush()
				envelopes := f.Envelopes()
				if len(envelopes) != 1 {
					t.Fatalf("got %d envelopes, want 1", len(envelopes))
				}
				payload := string(envelopes[0].Items[0].Payload)
				if !strings.Contains(payload, `"good":{"Value":"kept"}`) || strings.Contains(payload, `"bad"`) {
					t.Errorf("payload = %s", payload)
				}
			})
		})
	}
}

func TestCaptureCopiesAttachmentPayload(t *testing.T) {
	t.Parallel()
	bugtracktest.Run(t, func(t *testing.T, f *bugtracktest.Fixture) {
		payload := []byte("original")
		bugtrack.CaptureEvent(f.Context, &bugtrack.Event{
			Message:     "message",
			Attachments: []*bugtrack.Attachment{{Filename: "file.txt", Payload: payload}},
		})
		copy(payload, "reused!!")
		f.Flush()
		envelopes := f.Envelopes()
		if len(envelopes) != 1 || len(envelopes[0].Items) != 2 {
			t.Fatalf("got %d envelopes, want 1 with an event and an attachment", len(envelopes))
		}
		if got := string(envelopes[0].Items[1].Payload); got != "original" {
			t.Errorf("attachment payload = %q, want %q", got, "original")
		}
	})
}

func TestCaptureAddsModules(t *testing.T) {
	t.Parallel()
	bugtracktest.Run(t, func(t *testing.T, f *bugtracktest.Fixture) {
		bugtrack.CaptureMessage(f.Context, "message")
		f.Flush()
		if events := f.Events(); len(events) != 1 || len(events[0].Modules) == 0 {
			t.Errorf("sent events have no modules: %+v", events)
		}
	})
}

func TestMaxErrorDepth(t *testing.T) {
	t.Parallel()
	bugtracktest.Run(t, func(t *testing.T, f *bugtracktest.Fixture) {
		err := errors.New("1")
		for i := 2; i <= 5; i++ {
			err = fmt.Errorf("%d: %w", i, err)
		}
		bugtrack.CaptureError(f.Context, err)
		f.Flush()
		if events := f.Events(); len(events) != 1 || len(events[0].Exception) != 3 {
			t.Errorf("got %+v, want 1 event with 3 exceptions", events)
		}
	}, bugtracktest.WithClientOptions(bugtrack.ClientOptions{MaxErrorDepth: 3}))
}

func TestFlushSendsAtMost100LogsPerEnvelope(t *testing.T) {
	t.Parallel()
	bugtracktest.Run(t, func(t *testing.T, f *bugtracktest.Fixture) {
		logger := bugtrack.NewLogger(f.Context)
		for range 250 {
			logger.Info().Emit("log")
		}
		f.Client.Flush(f.Context)
		total := 0
		for _, envelope := range f.Envelopes() {
			logs := 0
			for _, item := range envelope.Items {
				if item.Header.Type == protocol.EnvelopeItemTypeLog {
					logs += *item.Header.ItemCount
				}
			}
			total += logs
			if logs > 100 {
				t.Errorf("envelope carries %d logs, want at most 100", logs)
			}
		}
		if total != 250 {
			t.Errorf("sent %d logs, want 250", total)
		}
	})
}
