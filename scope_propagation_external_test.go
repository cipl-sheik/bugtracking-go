package bugtrack_test

import (
	"context"
	"maps"
	"testing"

	"github.com/cipl-sheik/bugtracking-go"
	"github.com/cipl-sheik/bugtracking-go/internal/bugtracktest"
	"github.com/stretchr/testify/require"
)

func TestBaggageBeforeClientBinding(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name     string
		incoming bool
		baggage  string
	}{
		{name: "local trace"},
		{name: "incoming DSC", incoming: true, baggage: "bugtrack-trace_id=11111111111111111111111111111111,bugtrack-public_key=upstream,bugtrack-release=upstream,bugtrack-sample_rand=0.5"},
		{name: "incoming frozen empty DSC", incoming: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			f := bugtracktest.NewFixture(t, bugtracktest.WithClientOptions(bugtrack.ClientOptions{
				Dsn: "https://public@example.com/1", Release: "enabled",
			}))
			ctx := f.NewContext(context.Background())
			if test.incoming {
				propagation, err := bugtrack.PropagationContextFromHeaders("11111111111111111111111111111111-2222222222222222-1", test.baggage)
				require.NoError(t, err)
				bugtrack.ScopeFromContext(ctx).SetPropagationContext(propagation)
			}
			trace := bugtrack.GetTraceparent(ctx)
			disabled := bugtrack.ContextWithClient(ctx, bugtrack.NewNoopClient())
			before, err := bugtrack.DynamicSamplingContextFromHeader([]byte(bugtrack.GetBaggage(disabled)))
			require.NoError(t, err)
			want, err := bugtrack.DynamicSamplingContextFromHeader([]byte(test.baggage))
			require.NoError(t, err)
			require.Equal(t, want.Entries, before.Entries)

			after, err := bugtrack.DynamicSamplingContextFromHeader([]byte(bugtrack.GetBaggage(ctx)))
			require.NoError(t, err)
			if test.incoming {
				require.Equal(t, want.Entries, after.Entries)
			} else {
				require.Equal(t, "public", after.Entries["public_key"])
				require.Equal(t, "enabled", after.Entries["release"])
			}
			require.Equal(t, trace, bugtrack.GetTraceparent(ctx))
			require.NotEmpty(t, bugtrack.CaptureMessage(ctx, "after client binding"))
			f.Flush()
			require.Len(t, f.Events(), 1)
			if got := f.Envelopes()[0].Header.Trace; !maps.Equal(after.Entries, got) {
				t.Errorf("envelope trace = %v, want %v", got, after.Entries)
			}
		})
	}
}
