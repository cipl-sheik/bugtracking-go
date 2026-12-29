package bugtrackotel

import (
	"context"

	"github.com/cipl-sheik/bugtracking-go"
	"github.com/cipl-sheik/bugtracking-go/otel/internal/common"
)

type integration struct{}

// NewOtelIntegration registers OpenTelemetry linking with BugTrack.
//
// It links captured BugTrack errors, logs, and metrics to the active
// OpenTelemetry trace when a context carrying an active OTel span is used.
func NewOtelIntegration() bugtrack.Integration {
	return integration{}
}

func (integration) Name() string {
	return "OTel"
}

func (integration) SetupOnce(*bugtrack.Client) {}

func (integration) ResolveTraceContext(ctx context.Context) (bugtrack.TraceID, bugtrack.SpanID, bugtrack.Sampled, bool) {
	return common.ResolveTraceContextWithSampling(ctx)
}
