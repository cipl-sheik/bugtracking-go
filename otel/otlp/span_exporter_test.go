package bugtrackotlp

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/cipl-sheik/bugtracking-go/protocol"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
)

func TestOTLPTracesURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		dsn      string
		expected string
	}{
		{
			name:     "standard SaaS DSN",
			dsn:      "https://key@o123.ingest.bugtrack.local/456",
			expected: "https://o123.ingest.bugtrack.local/api/456/integration/otlp/v1/traces/",
		},
		{
			name:     "self-hosted with custom port",
			dsn:      "https://key@bugtrack.example.com:9000/789",
			expected: "https://bugtrack.example.com:9000/api/789/integration/otlp/v1/traces/",
		},
		{
			name:     "self-hosted with path prefix",
			dsn:      "https://key@bugtrack.example.com/prefix/123",
			expected: "https://bugtrack.example.com/prefix/api/123/integration/otlp/v1/traces/",
		},
		{
			name:     "http scheme with default port",
			dsn:      "http://key@localhost/1",
			expected: "http://localhost/api/1/integration/otlp/v1/traces/",
		},
		{
			name:     "http with non-default port",
			dsn:      "http://key@localhost:8080/1",
			expected: "http://localhost:8080/api/1/integration/otlp/v1/traces/",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dsn, err := protocol.NewDsn(tt.dsn)
			if err != nil {
				t.Fatalf("failed to parse DSN: %v", err)
			}
			got := otlpTracesURL(dsn).String()
			if got != tt.expected {
				t.Errorf("otlpTracesURL() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestBugTrackAuthHeaders(t *testing.T) {
	t.Parallel()

	dsn, err := protocol.NewDsn("https://mykey@o123.ingest.bugtrack.local/456")
	if err != nil {
		t.Fatalf("failed to parse DSN: %v", err)
	}

	headers := bugtrackAuthHeaders(dsn)

	auth, ok := headers["X-Bugtrack-Auth"]
	if !ok {
		t.Fatal("expected X-Bugtrack-Auth header")
	}

	if !strings.Contains(auth, "bugtrack_key=mykey") {
		t.Errorf("auth header missing bugtrack_key: %s", auth)
	}
	if !strings.Contains(auth, "bugtrack_version=7") {
		t.Errorf("auth header missing bugtrack_version: %s", auth)
	}
	if !strings.Contains(auth, "bugtrack_client=bugtrack.go/") {
		t.Errorf("auth header missing bugtrack_client: %s", auth)
	}
}

func TestNewSpanExporter_Errors(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("no DSN", func(t *testing.T) {
		t.Parallel()
		_, err := NewTraceExporter(ctx, "")
		if err == nil {
			t.Fatal("expected error when no DSN provided")
		}
		if !strings.Contains(err.Error(), "dsn must be provided") {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("invalid DSN", func(t *testing.T) {
		t.Parallel()
		_, err := NewTraceExporter(ctx, "not-a-valid-dsn")
		if err == nil {
			t.Fatal("expected error for invalid DSN")
		}
		if !strings.Contains(err.Error(), "invalid DSN") {
			t.Errorf("unexpected error: %v", err)
		}
	})
}

func TestBuildOTLPOptions_WithDSN(t *testing.T) {
	t.Parallel()

	opts, err := buildOTLPOptions("https://testkey@o123.ingest.bugtrack.local/789")
	if err != nil {
		t.Fatalf("buildOTLPOptions() error = %v", err)
	}
	if len(opts) == 0 {
		t.Fatal("expected otlp options")
	}
}

func TestBuildOTLPOptions_WithAdditionalClientOptions(t *testing.T) {
	t.Parallel()

	cfg := &config{}
	WithTimeout(3 * time.Second)(cfg)
	WithCompression(otlptracehttp.GzipCompression)(cfg)
	WithProxy(func(*http.Request) (*url.URL, error) { return nil, nil })(cfg)

	opts, err := buildOTLPOptions("https://testkey@o123.ingest.bugtrack.local/789", cfg.otlpOptions...)
	if err != nil {
		t.Fatalf("buildOTLPOptions() error = %v", err)
	}
	if len(opts) < 6 {
		t.Fatalf("expected defaults plus custom options, got %d", len(opts))
	}
}
