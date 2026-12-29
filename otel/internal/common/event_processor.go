package common

import (
	"context"

	"github.com/cipl-sheik/bugtracking-go"
	"go.opentelemetry.io/otel/trace"
)

// ResolveTraceContextWithSampling returns BugTrack IDs and the active OTel span's sampling decision.
func ResolveTraceContextWithSampling(ctx context.Context) (bugtrack.TraceID, bugtrack.SpanID, bugtrack.Sampled, bool) {
	if ctx == nil {
		return bugtrack.TraceID{}, bugtrack.SpanID{}, bugtrack.SampledUndefined, false
	}

	otelSpanContext := trace.SpanContextFromContext(ctx)
	if !otelSpanContext.IsValid() {
		return bugtrack.TraceID{}, bugtrack.SpanID{}, bugtrack.SampledUndefined, false
	}

	sampled := bugtrack.SampledFalse
	if otelSpanContext.IsSampled() {
		sampled = bugtrack.SampledTrue
	}
	return bugtrack.TraceID(otelSpanContext.TraceID()), bugtrack.SpanID(otelSpanContext.SpanID()), sampled, true
}
