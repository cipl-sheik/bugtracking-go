package crosstest

import (
	"context"
	"testing"

	"github.com/cipl-sheik/bugtracking-go"
	bugtrackgrpc "github.com/cipl-sheik/bugtracking-go/grpc"
	"github.com/cipl-sheik/bugtracking-go/internal/bugtracktest"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestGRPCServerLinksManualErrorsLogsMetricsAndPanicsToOTel(t *testing.T) {
	t.Parallel()
	otelCtx, traceID, spanID := fixedOTelContext()

	bugtracktest.Run(t, func(t *testing.T, f *bugtracktest.Fixture) {
		const identifier = "grpc"
		baseCtx := f.NewContext(context.Background())
		logger := bugtrack.NewLogger(baseCtx)
		meter := bugtrack.NewMeter(baseCtx)
		ctx := metadata.NewIncomingContext(f.NewContext(otelCtx), metadata.Pairs("x-request-id", "req-123"))
		interceptor := bugtrackgrpc.UnaryServerInterceptor(bugtrackgrpc.ServerOptions{WaitForDelivery: true})

		_, err := interceptor(ctx, nil, &grpc.UnaryServerInfo{
			FullMethod: "/test.TestService/Method",
		}, func(ctx context.Context, _ any) (any, error) {
			sendSignals(ctx, identifier, logger, meter)
			return nil, nil
		})
		if status.Code(err) != codes.Internal {
			t.Fatalf("status code = %s, want %s", status.Code(err), codes.Internal)
		}

		f.Flush()
		requireRequestSignalsLinked(t, f, traceID, spanID, identifier)
	}, otelOpts()...)
}
