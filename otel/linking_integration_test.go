package bugtrackotel_test

import (
	"context"
	"testing"

	"github.com/cipl-sheik/bugtracking-go"
	"github.com/cipl-sheik/bugtracking-go/internal/bugtracktest"
	bugtrackotel "github.com/cipl-sheik/bugtracking-go/otel"
	"github.com/stretchr/testify/assert"
	"go.opentelemetry.io/otel/trace"
)

func TestExternalSamplingPropagation(t *testing.T) {
	t.Parallel()
	bugtracktest.Run(t, func(t *testing.T, fixture *bugtracktest.Fixture) {
		ctx := fixture.NewContext(context.Background())
		traceID, spanID := trace.TraceID{1}, trace.SpanID{2}
		ids := traceID.String() + "-" + spanID.String()
		for _, native := range []bool{false, true} {
			if native {
				rootCtx, root := bugtrack.StartSpan(ctx, "native")
				defer root.Finish()
				ctx = rootCtx
			}
			for _, test := range []struct {
				name   string
				flags  trace.TraceFlags
				bugtrack string
				w3c    string
			}{
				{name: "sampled", flags: trace.FlagsSampled, bugtrack: "-1", w3c: "-01"},
				{name: "unsampled", bugtrack: "-0", w3c: "-00"},
			} {
				external := trace.NewSpanContext(trace.SpanContextConfig{TraceID: traceID, SpanID: spanID, TraceFlags: test.flags})
				linked := trace.ContextWithSpanContext(ctx, external)
				assert.Equal(t, ids+test.bugtrack, bugtrack.GetTraceparent(linked), "native=%t sampled=%s", native, test.name)
				assert.Equal(t, "00-"+ids+test.w3c, bugtrack.GetTraceparentW3C(linked), "native=%t sampled=%s", native, test.name)
			}
		}
	}, bugtracktest.WithClientOptions(bugtrack.ClientOptions{TracesSampleRate: new(1.0),
		Integrations: func(in []bugtrack.Integration) []bugtrack.Integration {
			return append(in, bugtrackotel.NewOtelIntegration())
		},
	}))
}
