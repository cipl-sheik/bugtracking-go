package bugtrack

import (
	"encoding/json"
	"testing"

	"github.com/cipl-sheik/bugtracking-go/protocol"
	"github.com/google/go-cmp/cmp"
)

func TestResolveDSN(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		dsn       string
		ingestURL string
		key       string
		want      string
	}{
		{
			name: "ingest url and key",
			dsn:  "https://appradar.example/api/v1/ingest",
			key:  "btk_prefix_secret",
			want: "https://btk_prefix_secret@appradar.example/1",
		},
		{
			name:      "url env and key",
			ingestURL: "https://appradar.example/api/v1/ingest",
			key:       "btk_prefix_secret",
			want:      "https://btk_prefix_secret@appradar.example/1",
		},
		{
			name: "valid dsn",
			dsn:  "https://public@bugtrack.example/42",
			want: "https://public@bugtrack.example/42",
		},
		{
			name: "malformed dsn",
			dsn:  "not-a-dsn",
			want: "not-a-dsn",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := resolveDSN(tt.dsn, tt.ingestURL, tt.key); got != tt.want {
				t.Errorf("resolveDSN() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestEventToIngestUsesMessage(t *testing.T) {
	t.Parallel()

	body, err := eventToIngest([]byte(`{"event_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","level":"warning","message":"HTTP 404 Not Found","platform":"go"}`))
	if err != nil {
		t.Fatal(err)
	}
	var got ingestEvent
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	got.Timestamp = ""
	want := ingestEvent{
		EventID:  "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
		Level:    "warning",
		Platform: "go",
		Exception: ingestException{
			Type:    "Error",
			Message: "HTTP 404 Not Found",
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("eventToIngest() mismatch (-want +got):\n%s", diff)
	}
}

func TestIngestEndpointFromDSN(t *testing.T) {
	t.Parallel()

	dsn, err := protocol.NewDsn("https://btk_prefix_secret@appradar.example/1")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := ingestEndpoint(dsn), "https://appradar.example/api/v1/ingest"; got != want {
		t.Errorf("ingestEndpoint() = %q, want %q", got, want)
	}
}
