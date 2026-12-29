// SPDX-License-Identifier: Apache-2.0
// Part of this code is derived from [github.com/johnbellone/grpc-middleware-bugtrack], licensed under the Apache 2.0 License.

package bugtrackgrpc

import (
	"context"
	"errors"
	"io"
	"strings"
	"sync"

	"github.com/cipl-sheik/bugtracking-go"
	"github.com/cipl-sheik/bugtracking-go/internal/traceutils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const defaultClientOperationName = "rpc.client"

func createOrUpdateMetadata(ctx context.Context) context.Context {
	md, _ := metadata.FromOutgoingContext(ctx)
	trace, baggage, _ := traceutils.OutgoingHeaders(ctx, strings.Join(md.Get(bugtrack.BugTrackBaggageHeader), ","), false)
	if trace == "" {
		return ctx
	}
	md = md.Copy()
	md.Set(bugtrack.BugTrackTraceHeader, trace)
	if baggage == "" {
		md.Delete(bugtrack.BugTrackBaggageHeader)
	} else {
		md.Set(bugtrack.BugTrackBaggageHeader, baggage)
	}
	return metadata.NewOutgoingContext(ctx, md)
}

func finishSpan(span *bugtrack.Span, err error) {
	if span == nil {
		return
	}
	setRPCStatus(span, err)
	span.Finish()
}

func startClientSpan(ctx context.Context, method string) (context.Context, *bugtrack.Span) {
	client := bugtrack.ClientFromContext(ctx)
	if !client.IsEnabled() {
		return ctx, nil
	}
	client.SetSDKIdentifier(sdkIdentifier)
	parentSpan := bugtrack.SpanFromContext(ctx)
	if parentSpan == nil {
		return createOrUpdateMetadata(ctx), nil
	}

	name, service, rpcMethod := parseGRPCMethod(method)
	ctx, span := bugtrack.StartSpan(
		ctx,
		name,
		bugtrack.WithOpName(defaultClientOperationName),
		bugtrack.WithSpanOrigin(bugtrack.SpanOriginGrpc),
	)
	if service != "" {
		span.SetData("rpc.service", service)
	}
	if rpcMethod != "" {
		span.SetData("rpc.method", rpcMethod)
	}
	span.SetData("rpc.system", "grpc")

	ctx = createOrUpdateMetadata(ctx)
	return ctx, span
}

func UnaryClientInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context,
		method string,
		req, reply any,
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		callOpts ...grpc.CallOption) (err error) {
		ctx, span := startClientSpan(ctx, method)
		defer func() {
			finishSpan(span, err)
		}()

		err = invoker(ctx, method, req, reply, cc, callOpts...)
		return err
	}
}

func StreamClientInterceptor() grpc.StreamClientInterceptor {
	return func(ctx context.Context,
		desc *grpc.StreamDesc,
		cc *grpc.ClientConn,
		method string,
		streamer grpc.Streamer,
		callOpts ...grpc.CallOption) (grpc.ClientStream, error) {
		ctx, span := startClientSpan(ctx, method)

		stream, err := streamer(ctx, desc, cc, method, callOpts...)
		if err != nil {
			finishSpan(span, err)
			return nil, err
		}
		if stream == nil {
			nilErr := status.Error(codes.Internal, "streamer returned nil stream without error")
			finishSpan(span, nilErr)
			return nil, nilErr
		}
		if span == nil {
			return stream, nil
		}

		wrappedStream := &bugtrackClientStream{
			ClientStream:  stream,
			serverStreams: desc != nil && desc.ServerStreams,
			span:          span,
		}
		wrappedStream.stopMonitor = context.AfterFunc(ctx, func() {
			wrappedStream.finish(ctx.Err())
		})
		return wrappedStream, nil
	}
}

type bugtrackClientStream struct {
	grpc.ClientStream
	serverStreams bool
	span          *bugtrack.Span
	stopMonitor   func() bool
	finishOnce    sync.Once
}

func (s *bugtrackClientStream) Header() (metadata.MD, error) {
	md, err := s.ClientStream.Header()
	if err != nil {
		s.finish(err)
	}
	return md, err
}
func (s *bugtrackClientStream) SendMsg(m any) error {
	err := s.ClientStream.SendMsg(m)
	if err != nil && !errors.Is(err, io.EOF) {
		s.finish(err)
	}
	return err
}

func (s *bugtrackClientStream) RecvMsg(m any) error {
	err := s.ClientStream.RecvMsg(m)
	switch {
	case err == nil && !s.serverStreams:
		s.finish(nil)
	case errors.Is(err, io.EOF):
		s.finish(nil)
	case err != nil:
		s.finish(err)
	}
	return err
}

func (s *bugtrackClientStream) finish(err error) {
	s.finishOnce.Do(func() {
		if s.stopMonitor != nil {
			s.stopMonitor()
		}
		finishSpan(s.span, err)
	})
}
