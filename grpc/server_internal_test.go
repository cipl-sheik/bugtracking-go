package bugtrackgrpc

import (
	"testing"

	"github.com/cipl-sheik/bugtracking-go"
	"github.com/cipl-sheik/bugtracking-go/internal/testutils"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/grpc/metadata"
)

func TestMetadataToContext(t *testing.T) {
	tests := []struct {
		name   string
		client *bugtrack.Client
		md     metadata.MD
		want   map[string]any
	}{
		{
			name: "default snapshot filters values and keeps keys",
			client: func() *bugtrack.Client {
				client, err := bugtrack.NewClient(bugtrack.ClientOptions{Dsn: "https://key@bugtrack.local/1"})
				if err != nil {
					t.Fatal(err)
				}
				return client
			}(),
			md: metadata.MD{
				"authorization": []string{"Bearer secret"},
				"x-request-id":  []string{"req-123"},
			},
			want: map[string]any{
				"authorization": "[Filtered]",
				"x-request-id":  "req-123",
			},
		},
		{
			name: "explicit data collection filters values and keeps keys",
			client: func() *bugtrack.Client {
				client, err := bugtrack.NewClient(bugtrack.ClientOptions{
					Dsn: "https://key@bugtrack.local/1",
					DataCollection: &bugtrack.DataCollection{
						HTTPHeaders: &bugtrack.HeaderCollectionConfig{
							Request: &bugtrack.KeyValueCollectionBehavior{Mode: bugtrack.CollectionDenyList},
						},
					},
				})
				if err != nil {
					t.Fatal(err)
				}
				return client
			}(),
			md: metadata.MD{
				"authorization": []string{"Bearer secret"},
				"x-request-id":  []string{"req-123"},
			},
			want: map[string]any{
				"authorization": "[Filtered]",
				"x-request-id":  "req-123",
			},
		},
		{
			name: "cookie metadata is filtered by cookie name",
			client: func() *bugtrack.Client {
				client, err := bugtrack.NewClient(bugtrack.ClientOptions{
					Dsn:            "https://key@bugtrack.local/1",
					DataCollection: &bugtrack.DataCollection{},
				})
				if err != nil {
					t.Fatal(err)
				}
				return client
			}(),
			md: metadata.MD{
				"cookie":       []string{"session=secret; theme=dark"},
				"set-cookie":   []string{"auth_token=secret; password=hunter2; preference=blue"},
				"x-request-id": []string{"req-123"},
			},
			want: map[string]any{
				"cookie":       "session=[Filtered]; theme=dark",
				"set-cookie":   "auth_token=[Filtered]; password=[Filtered]; preference=blue",
				"x-request-id": "req-123",
			},
		},
		{
			name: "set-cookie metadata preserves attributes per cookie",
			client: func() *bugtrack.Client {
				client, err := bugtrack.NewClient(bugtrack.ClientOptions{
					Dsn:            "https://key@bugtrack.local/1",
					DataCollection: &bugtrack.DataCollection{},
				})
				if err != nil {
					t.Fatal(err)
				}
				return client
			}(),
			md: metadata.MD{
				"set-cookie": []string{
					"sessionid=abc123; Path=/; HttpOnly",
					"theme=dark; Path=/settings; Secure",
				},
			},
			want: map[string]any{
				"set-cookie": "sessionid=[Filtered]; Path=/; HttpOnly, theme=dark; Path=/settings; Secure",
			},
		},
		{
			name: "cookie metadata can be disabled separately",
			client: func() *bugtrack.Client {
				client, err := bugtrack.NewClient(bugtrack.ClientOptions{
					Dsn: "https://key@bugtrack.local/1",
					DataCollection: &bugtrack.DataCollection{
						Cookies: &bugtrack.KeyValueCollectionBehavior{Mode: bugtrack.CollectionOff},
					},
				})
				if err != nil {
					t.Fatal(err)
				}
				return client
			}(),
			md: metadata.MD{
				"cookie":       []string{"session=secret"},
				"x-request-id": []string{"req-123"},
			},
			want: map[string]any{
				"x-request-id": "req-123",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if diff := cmp.Diff(tt.want, metadataToContext(tt.client, tt.md), testutils.EquateKeyValueStrings()); diff != "" {
				t.Errorf("metadata context mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
