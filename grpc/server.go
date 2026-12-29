// SPDX-License-Identifier: Apache-2.0
// Part of this code is derived from [github.com/johnbellone/grpc-middleware-bugtrack], licensed under the Apache 2.0 License.

package bugtrackgrpc

import (
	"context"
	"strings"
	"time"

	"github.com/cipl-sheik/bugtracking-go"
	"github.com/cipl-sheik/bugtracking-go/internal/util"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const (
	sdkIdentifier              = "bugtrack.go.grpc"
	defaultServerOperationName = "rpc.server"
	internalServerErrorMessage = "internal server error"
)

type ServerOptions struct {
	// Repanic determines whether the application should re-panic after recovery.
	Repanic bool

	// WaitForDelivery determines if the interceptor should block until events are sent to BugTrack.
	WaitForDelivery bool

	// Timeout sets the maximum duration for BugTrack event delivery.
	Timeout time.Duration
}

func (o *ServerOptions) setDefaults() {
	if o.Timeout == 0 {
		o.Timeout = bugtrack.DefaultFlushTimeout
	}
}

func recoverWithBugTrack(ctx context.Context, o ServerOptions, onRecover func()) {
	if r := recover(); r != nil {
		eventID := bugtrack.Recover(ctx, r)

		if onRecover != nil {
			onRecover()
		}

		if eventID != "" && o.WaitForDelivery {
			util.FlushWithTimeout(bugtrack.ClientFromContext(ctx), o.Timeout)
		}

		if o.Repanic {
			panic(r)
		}
	}
}

func traceHeadersFromContext(ctx context.Context) (metadata.MD, string, string) {
	md, _ := metadata.FromIncomingContext(ctx)
	return md, getFirstHeader(md, bugtrack.BugTrackTraceHeader), strings.Join(md.Get(bugtrack.BugTrackBaggageHeader), ",")
}

func startServerTransaction(ctx context.Context, fullMethod string) (context.Context, *bugtrack.Span, bool) {
	owned := bugtrack.SpanFromContext(ctx) == nil
	ctx, scope := bugtrack.WithScope(ctx)
	client := bugtrack.ClientFromContext(ctx)
	client.SetSDKIdentifier(sdkIdentifier)

	md, bugtrackTraceHeader, bugtrackBaggageHeader := traceHeadersFromContext(ctx)
	name, service, method := parseGRPCMethod(fullMethod)

	setScopeMetadata(scope, client, name, md)

	var transaction *bugtrack.Span
	if owned {
		ctx, transaction = bugtrack.StartSpan(
			ctx,
			name,
			bugtrack.ContinueFromHeaders(bugtrackTraceHeader, bugtrackBaggageHeader),
			bugtrack.WithOpName(defaultServerOperationName),
			bugtrack.WithTransactionSource(bugtrack.SourceRoute),
			bugtrack.WithSpanOrigin(bugtrack.SpanOriginGrpc),
		)
		if service != "" {
			transaction.SetData("rpc.service", service)
		}
		if method != "" {
			transaction.SetData("rpc.method", method)
		}
		transaction.SetData("rpc.system", "grpc")
	}

	return ctx, transaction, owned
}

func setRPCStatus(span *bugtrack.Span, err error) {
	code := grpcStatusCode(err)
	span.Status = toSpanStatus(code)
	span.SetData("rpc.grpc.status_code", int(code))
}

func grpcStatusCode(err error) codes.Code {
	if err == nil {
		return codes.OK
	}

	if s, ok := status.FromError(err); ok {
		return s.Code()
	}

	return status.FromContextError(err).Code()
}

func UnaryServerInterceptor(opts ServerOptions) grpc.UnaryServerInterceptor {
	opts.setDefaults()

	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		ctx, transaction, owned := startServerTransaction(ctx, info.FullMethod)
		if owned {
			defer func() {
				setRPCStatus(transaction, err)
				transaction.Finish()
			}()
		}

		defer recoverWithBugTrack(ctx, opts, func() {
			err = status.Error(codes.Internal, internalServerErrorMessage)
		})

		resp, err = handler(ctx, req)

		return resp, err
	}
}

// StreamServerInterceptor provides BugTrack integration for streaming gRPC calls.
func StreamServerInterceptor(opts ServerOptions) grpc.StreamServerInterceptor {
	opts.setDefaults()
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) (err error) {
		ctx, transaction, owned := startServerTransaction(ss.Context(), info.FullMethod)
		if owned {
			defer func() {
				setRPCStatus(transaction, err)
				transaction.Finish()
			}()
		}

		stream := wrapServerStream(ctx, ss)

		defer recoverWithBugTrack(ctx, opts, func() {
			err = status.Error(codes.Internal, internalServerErrorMessage)
		})

		err = handler(srv, stream)

		return err
	}
}

func getFirstHeader(md metadata.MD, key string) string {
	if values := md.Get(key); len(values) > 0 {
		return values[0]
	}
	return ""
}

func setScopeMetadata(scope *bugtrack.Scope, client *bugtrack.Client, method string, md metadata.MD) {
	scope.SetContext("grpc", bugtrack.Context{
		"method":   method,
		"metadata": metadataToContext(client, md),
	})
}

func filterMetadataCookies(dc bugtrack.DataCollection, key string, values []string) (string, bool) {
	var cookies string
	if strings.EqualFold(key, "set-cookie") {
		cookies = dc.FilterSetCookies(values)
	} else {
		cookies = dc.FilterCookies(values)
	}
	return cookies, cookies != ""
}

func metadataToContext(client *bugtrack.Client, md metadata.MD) map[string]any {
	if len(md) == 0 {
		return nil
	}

	dc := client.GetDataCollection()
	raw := make(map[string]string, len(md))
	for key, values := range md {
		if len(values) == 0 {
			continue
		}

		value := strings.Join(values, ",")
		if strings.EqualFold(key, "cookie") || strings.EqualFold(key, "set-cookie") {
			var ok bool
			value, ok = filterMetadataCookies(dc, key, values)
			if !ok {
				continue
			}
		}

		raw[key] = value
	}
	filtered := dc.FilterRequestHeaders(raw)
	if len(filtered) == 0 {
		return nil
	}
	ctx := make(map[string]any, len(filtered))
	for key, value := range filtered {
		ctx[key] = value
	}
	return ctx
}

// parseGRPCMethod parses a gRPC full method name and returns the span name, service, and method components.
//
// It expects the format "/service/method" and parsing is compatible with:
// https://github.com/grpc/grpc-go/blob/v1.79.3/internal/grpcutil/method.go#L28
//
// Returns the original string as name and empty service/method if the format is invalid.
func parseGRPCMethod(fullMethod string) (name, service, method string) {
	if !strings.HasPrefix(fullMethod, "/") {
		return fullMethod, "", ""
	}
	name = fullMethod[1:]
	pos := strings.Index(name, "/")
	if pos < 0 {
		return name, "", ""
	}
	return name, name[:pos], name[pos+1:]
}

// wrapServerStream wraps a grpc.ServerStream, allowing you to inject a custom context.
func wrapServerStream(ctx context.Context, ss grpc.ServerStream) grpc.ServerStream {
	return &wrappedServerStream{ServerStream: ss, ctx: ctx}
}

// wrappedServerStream is a wrapper around grpc.ServerStream that overrides the Context method.
type wrappedServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

// Context returns the custom context for the stream.
func (w *wrappedServerStream) Context() context.Context {
	return w.ctx
}

var codeToSpanStatus = map[codes.Code]bugtrack.SpanStatus{
	codes.OK:                 bugtrack.SpanStatusOK,
	codes.Canceled:           bugtrack.SpanStatusCanceled,
	codes.Unknown:            bugtrack.SpanStatusUnknown,
	codes.InvalidArgument:    bugtrack.SpanStatusInvalidArgument,
	codes.DeadlineExceeded:   bugtrack.SpanStatusDeadlineExceeded,
	codes.NotFound:           bugtrack.SpanStatusNotFound,
	codes.AlreadyExists:      bugtrack.SpanStatusAlreadyExists,
	codes.PermissionDenied:   bugtrack.SpanStatusPermissionDenied,
	codes.ResourceExhausted:  bugtrack.SpanStatusResourceExhausted,
	codes.FailedPrecondition: bugtrack.SpanStatusFailedPrecondition,
	codes.Aborted:            bugtrack.SpanStatusAborted,
	codes.OutOfRange:         bugtrack.SpanStatusOutOfRange,
	codes.Unimplemented:      bugtrack.SpanStatusUnimplemented,
	codes.Internal:           bugtrack.SpanStatusInternalError,
	codes.Unavailable:        bugtrack.SpanStatusUnavailable,
	codes.DataLoss:           bugtrack.SpanStatusDataLoss,
	codes.Unauthenticated:    bugtrack.SpanStatusUnauthenticated,
}

func toSpanStatus(code codes.Code) bugtrack.SpanStatus {
	if spanStatus, ok := codeToSpanStatus[code]; ok {
		return spanStatus
	}
	return bugtrack.SpanStatusUndefined
}
