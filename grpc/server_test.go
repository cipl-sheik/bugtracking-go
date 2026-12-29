package bugtrackgrpc_test

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/cipl-sheik/bugtracking-go"
	bugtrackgrpc "github.com/cipl-sheik/bugtracking-go/grpc"
	"github.com/cipl-sheik/bugtracking-go/internal/bugtracktest"
	"github.com/cipl-sheik/bugtracking-go/internal/testutils"
	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// stubServerStream provides a minimal grpc.ServerStream for testing.
type stubServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (s *stubServerStream) Context() context.Context { return s.ctx }

type flushCountingTransport struct {
	bugtracktest.Transport
	flushes atomic.Int32
}

func (t *flushCountingTransport) Flush(context.Context) bool {
	t.flushes.Add(1)
	return true
}

// txSummary is a comparable snapshot of the span/transaction fields we assert.
type txSummary struct {
	Name   string
	Op     string
	Status string
	Data   map[string]any
	GRPC   map[string]any
}

func summarizeTx(tx *bugtrack.Transaction) txSummary {
	s := txSummary{
		Name:   tx.Name,
		Op:     tx.Trace.Op,
		Status: tx.Trace.Status.String(),
		Data:   tx.Trace.Data,
	}
	if g, ok := tx.Contexts["grpc"]; ok {
		s.GRPC = g
	}
	return s
}

func TestUnaryServerInterceptor(t *testing.T) {
	transport := initMockTransport(t)
	interceptor := bugtrackgrpc.UnaryServerInterceptor(bugtrackgrpc.ServerOptions{})
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-request-id", "req-123"))

	_, err := interceptor(ctx, nil, &grpc.UnaryServerInfo{
		FullMethod: "/test.TestService/Method",
	}, func(ctx context.Context, _ any) (any, error) {
		require.NotNil(t, bugtrack.ScopeFromContext(ctx))
		require.NotNil(t, bugtrack.SpanFromContext(ctx))
		return struct{}{}, nil
	})

	require.NoError(t, err)
	testutils.FlushWithTimeout(bugtrack.ClientFromContext(context.Background()), testutils.FlushTimeout())

	transactions := transport.Transactions()
	require.Len(t, transactions, 1)
	if diff := cmp.Diff(txSummary{
		Name:   "test.TestService/Method",
		Op:     "rpc.server",
		Status: bugtrack.SpanStatusOK.String(),
		Data: map[string]any{
			"rpc.system":           "grpc",
			"rpc.service":          "test.TestService",
			"rpc.method":           "Method",
			"rpc.grpc.status_code": float64(codes.OK),
		},
		GRPC: map[string]any{
			"method":   "test.TestService/Method",
			"metadata": map[string]any{"x-request-id": "req-123"},
		},
	}, summarizeTx(transactions[0])); diff != "" {
		t.Errorf("transaction mismatch (-want +got):\n%s", diff)
	}
}

func TestUnaryServerInterceptor_ContinuesIncomingTrace(t *testing.T) {
	const traceID = "0123456789abcdef0123456789abcdef"
	const parentSpanID = "0123456789abcdef"

	transport := initMockTransport(t)
	interceptor := bugtrackgrpc.UnaryServerInterceptor(bugtrackgrpc.ServerOptions{})
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(
		bugtrack.BugTrackTraceHeader, traceID+"-"+parentSpanID+"-1",
		bugtrack.BugTrackBaggageHeader, "bugtrack-release=1.0",
		bugtrack.BugTrackBaggageHeader, "bugtrack-trace_id="+traceID,
	))

	_, err := interceptor(ctx, nil, &grpc.UnaryServerInfo{
		FullMethod: "/test.TestService/Method",
	}, func(ctx context.Context, _ any) (any, error) {
		span := bugtrack.SpanFromContext(ctx)
		require.NotNil(t, span)
		assert.Equal(t, traceID, span.TraceID.String())
		assert.Equal(t, parentSpanID, span.ParentSpanID.String())
		assert.Contains(t, span.ToBaggage(), "bugtrack-release=1.0")
		assert.Contains(t, span.ToBaggage(), "bugtrack-trace_id="+traceID)
		return struct{}{}, nil
	})

	require.NoError(t, err)
	testutils.FlushWithTimeout(bugtrack.ClientFromContext(context.Background()), testutils.FlushTimeout())
	transactions := transport.Transactions()
	require.Len(t, transactions, 1)
	assert.Equal(t, traceID, transactions[0].Trace.TraceID.String())
	t.Run("reuses an active child without finishing its root", func(t *testing.T) {
		f := bugtracktest.NewFixture(t, bugtracktest.WithClientOptions(bugtrack.ClientOptions{TracesSampleRate: new(1.0)}))
		outerCtx, outer := bugtrack.StartSpan(f.NewContext(context.Background()), "gateway")
		childCtx, child := bugtrack.StartSpan(outerCtx, "gateway.grpc")
		type key struct{}
		ctx := context.WithValue(childCtx, key{}, "preserved")
		_, err := interceptor(ctx, nil, &grpc.UnaryServerInfo{FullMethod: "/test.TestService/Method"}, func(ctx context.Context, _ any) (any, error) {
			require.Same(t, child, bugtrack.SpanFromContext(ctx))
			require.Same(t, outer, bugtrack.TransactionFromContext(ctx))
			require.Equal(t, "preserved", ctx.Value(key{}))
			return struct{}{}, nil
		})
		require.NoError(t, err)
		require.Equal(t, "gateway", outer.Name)
		require.True(t, outer.EndTime.IsZero(), "interceptor finished a borrowed transaction")
		child.Finish()
		outer.Finish()
		f.Flush()
		require.Len(t, f.Transactions(), 1)
	})
}

func TestUnaryServerInterceptor_RequestIsolation(t *testing.T) {
	t.Parallel()
	f := bugtracktest.NewFixture(t)
	parentCtx := f.NewContext(context.Background())
	interceptor := bugtrackgrpc.UnaryServerInterceptor(bugtrackgrpc.ServerOptions{})
	bugtracktest.CheckRequestIsolation(t, func() (context.Context, context.Context, error) {
		ctx, cancel := context.WithCancel(parentCtx)
		defer cancel()
		var requestCtx context.Context
		_, err := interceptor(ctx, nil, &grpc.UnaryServerInfo{FullMethod: "/test.TestService/Method"}, func(ctx context.Context, _ any) (any, error) {
			requestCtx = ctx
			return struct{}{}, nil
		})
		return requestCtx, nil, err
	})
}

func TestUnaryServerInterceptor_ScrubsSensitiveMetadata(t *testing.T) {
	transport := initMockTransport(t)
	interceptor := bugtrackgrpc.UnaryServerInterceptor(bugtrackgrpc.ServerOptions{})
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(
		"authorization", "Bearer secret-token",
		"x-api-key", "top-secret",
		"cookie", "session=secret",
		"x-request-id", "req-123",
	))

	_, err := interceptor(ctx, nil, &grpc.UnaryServerInfo{
		FullMethod: "/test.TestService/Method",
	}, func(_ context.Context, _ any) (any, error) {
		return struct{}{}, nil
	})

	require.NoError(t, err)
	testutils.FlushWithTimeout(bugtrack.ClientFromContext(context.Background()), testutils.FlushTimeout())

	transactions := transport.Transactions()
	require.Len(t, transactions, 1)
	grpcContext := transactions[0].Contexts["grpc"]
	metadataContext, ok := grpcContext["metadata"].(map[string]any)
	require.True(t, ok)
	if diff := cmp.Diff(
		map[string]any{
			"authorization": "[Filtered]",
			"cookie":        "session=[Filtered]",
			"x-api-key":     "[Filtered]",
			"x-request-id":  "req-123",
		}, metadataContext,
		testutils.EquateKeyValueStrings(),
	); diff != "" {
		t.Fatalf("span data mismatch (-want +got):\n%s", diff)
	}
}

func TestUnaryServerInterceptor_Panic(t *testing.T) {
	tests := map[string]struct {
		options     bugtrackgrpc.ServerOptions
		wantRepanic bool
		wantFlush   bool
	}{
		"panic is recovered and returns Internal error": {
			options: bugtrackgrpc.ServerOptions{},
		},
		"panic is re-panicked when Repanic is set": {
			options:     bugtrackgrpc.ServerOptions{Repanic: true},
			wantRepanic: true,
		},
		"panic waits for delivery": {
			options:   bugtrackgrpc.ServerOptions{WaitForDelivery: true},
			wantFlush: true,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			eventsCh := make(chan *bugtrack.Event, 1)
			transport := &flushCountingTransport{}
			require.NoError(t, bugtrack.Init(bugtrack.ClientOptions{
				Transport: transport,
				BeforeSend: func(e *bugtrack.Event, _ *bugtrack.EventHint) *bugtrack.Event {
					eventsCh <- e
					return e
				},
				TracesSampleRate: new(1.0),
			}))

			interceptor := bugtrackgrpc.UnaryServerInterceptor(tc.options)
			ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-request-id", "req-123"))

			var (
				err       error
				recovered any
			)
			func() {
				defer func() { recovered = recover() }()
				_, err = interceptor(ctx, nil, &grpc.UnaryServerInfo{
					FullMethod: "/test.TestService/Method",
				}, func(context.Context, any) (any, error) {
					panic("test panic")
				})
			}()

			if tc.wantFlush {
				assert.Positive(t, transport.flushes.Load())
			}
			testutils.FlushWithTimeout(bugtrack.ClientFromContext(context.Background()), testutils.FlushTimeout())
			require.NotNil(t, <-eventsCh)

			if tc.wantRepanic {
				assert.Equal(t, "test panic", recovered)
			} else {
				assert.Nil(t, recovered)
				assert.Equal(t, codes.Internal, status.Code(err))
			}
		})
	}
}

func TestServerInterceptors_MapStatus(t *testing.T) {
	for _, tc := range []struct {
		name       string
		code       codes.Code
		wantStatus bugtrack.SpanStatus
	}{
		{"unary", codes.NotFound, bugtrack.SpanStatusNotFound},
		{"stream", codes.Unavailable, bugtrack.SpanStatusUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			transport := initMockTransport(t)
			rpcErr := status.Error(tc.code, "test error")
			var err error
			if tc.name == "unary" {
				_, err = bugtrackgrpc.UnaryServerInterceptor(bugtrackgrpc.ServerOptions{})(context.Background(), nil,
					&grpc.UnaryServerInfo{FullMethod: "/test.TestService/Method"},
					func(context.Context, any) (any, error) { return nil, rpcErr })
			} else {
				err = bugtrackgrpc.StreamServerInterceptor(bugtrackgrpc.ServerOptions{})(nil,
					&stubServerStream{ctx: context.Background()},
					&grpc.StreamServerInfo{FullMethod: "/test.TestService/StreamMethod"},
					func(any, grpc.ServerStream) error { return rpcErr })
			}
			assert.ErrorIs(t, err, rpcErr)
			testutils.FlushWithTimeout(bugtrack.ClientFromContext(context.Background()), testutils.FlushTimeout())

			transactions := transport.Transactions()
			require.Len(t, transactions, 1)
			summary := summarizeTx(transactions[0])
			assert.Equal(t, tc.wantStatus.String(), summary.Status)
			assert.Equal(t, float64(tc.code), summary.Data["rpc.grpc.status_code"])
		})
	}
}

func TestStreamServerInterceptor(t *testing.T) {
	transport := initMockTransport(t)
	interceptor := bugtrackgrpc.StreamServerInterceptor(bugtrackgrpc.ServerOptions{})
	ss := &stubServerStream{
		ctx: metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-request-id", "req-123")),
	}

	err := interceptor(nil, ss, &grpc.StreamServerInfo{
		FullMethod: "/test.TestService/StreamMethod",
	}, func(_ any, stream grpc.ServerStream) error {
		require.NotNil(t, bugtrack.ScopeFromContext(stream.Context()))
		require.NotNil(t, bugtrack.SpanFromContext(stream.Context()))
		md, ok := metadata.FromIncomingContext(stream.Context())
		require.True(t, ok)
		require.Contains(t, md, "x-request-id")
		return nil
	})

	require.NoError(t, err)
	testutils.FlushWithTimeout(bugtrack.ClientFromContext(context.Background()), testutils.FlushTimeout())

	transactions := transport.Transactions()
	require.Len(t, transactions, 1)
	if diff := cmp.Diff(txSummary{
		Name:   "test.TestService/StreamMethod",
		Op:     "rpc.server",
		Status: bugtrack.SpanStatusOK.String(),
		Data: map[string]any{
			"rpc.system":           "grpc",
			"rpc.service":          "test.TestService",
			"rpc.method":           "StreamMethod",
			"rpc.grpc.status_code": float64(codes.OK),
		},
		GRPC: map[string]any{
			"method":   "test.TestService/StreamMethod",
			"metadata": map[string]any{"x-request-id": "req-123"},
		},
	}, summarizeTx(transactions[0])); diff != "" {
		t.Errorf("transaction mismatch (-want +got):\n%s", diff)
	}
}

func TestStreamServerInterceptor_Panic(t *testing.T) {
	tests := map[string]struct {
		options     bugtrackgrpc.ServerOptions
		wantRepanic bool
	}{
		"panic is recovered and returns Internal error": {
			options: bugtrackgrpc.ServerOptions{},
		},
		"panic is re-panicked when Repanic is set": {
			options:     bugtrackgrpc.ServerOptions{Repanic: true},
			wantRepanic: true,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			eventsCh := make(chan *bugtrack.Event, 1)
			require.NoError(t, bugtrack.Init(bugtrack.ClientOptions{
				BeforeSend: func(e *bugtrack.Event, _ *bugtrack.EventHint) *bugtrack.Event {
					eventsCh <- e
					return e
				},
				TracesSampleRate: new(1.0),
			}))

			interceptor := bugtrackgrpc.StreamServerInterceptor(tc.options)
			ss := &stubServerStream{
				ctx: metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-request-id", "req-123")),
			}

			var (
				err       error
				recovered any
			)
			func() {
				defer func() { recovered = recover() }()
				err = interceptor(nil, ss, &grpc.StreamServerInfo{
					FullMethod: "/test.TestService/StreamMethod",
				}, func(_ any, _ grpc.ServerStream) error {
					panic("test panic")
				})
			}()

			testutils.FlushWithTimeout(bugtrack.ClientFromContext(context.Background()), testutils.FlushTimeout())
			require.NotNil(t, <-eventsCh)

			if tc.wantRepanic {
				assert.Equal(t, "test panic", recovered)
			} else {
				assert.Nil(t, recovered)
				assert.Equal(t, codes.Internal, status.Code(err))
			}
		})
	}
}
