package bugtrackiris

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/cipl-sheik/bugtracking-go"
	"github.com/cipl-sheik/bugtracking-go/internal/httpserver"
	"github.com/cipl-sheik/bugtracking-go/internal/util"
	"github.com/kataras/iris/v12"
)

// The identifier of the Iris SDK.
const (
	// sdkIdentifier is the identifier of the Iris SDK.
	sdkIdentifier = "bugtrack.go.iris"
)

type handler struct {
	repanic         bool
	waitForDelivery bool
	timeout         time.Duration
}

type Options struct {
	// Repanic configures whether BugTrack should repanic after recovery, in most cases it should be set to true,
	// as iris.Default includes it's own Recovery middleware what handles http responses.
	Repanic bool
	// WaitForDelivery configures whether you want to block the request before moving forward with the response.
	// Because Iris's default Recovery handler doesn't restart the application,
	// it's safe to either skip this option or set it to false.
	WaitForDelivery bool
	// Timeout for the event delivery requests.
	Timeout time.Duration
}

// New returns a function that satisfies iris.Handler interface
// It can be used with Use() method.
func New(options Options) iris.Handler {
	if options.Timeout == 0 {
		options.Timeout = bugtrack.DefaultFlushTimeout
	}

	return (&handler{
		repanic:         options.Repanic,
		timeout:         options.Timeout,
		waitForDelivery: options.WaitForDelivery,
	}).handle
}

// GetContext returns the context associated with the current request.
func GetContext(ctx iris.Context) context.Context {
	return ctx.Request().Context()
}

func (h *handler) handle(ctx iris.Context) {
	r := ctx.Request()
	created := bugtrack.SpanFromContext(r.Context()) == nil
	reportStatusIssue := !httpserver.Nested(r.Context())
	requestCtx, scope := bugtrack.WithScope(r.Context())

	bugtrack.ClientFromContext(requestCtx).SetSDKIdentifier(sdkIdentifier)

	options := []bugtrack.SpanOption{
		bugtrack.ContinueFromRequest(r),
		bugtrack.WithOpName("http.server"),
		bugtrack.WithTransactionSource(bugtrack.SourceRoute),
		bugtrack.WithSpanOrigin(bugtrack.SpanOriginIris),
	}

	currentRoute := ctx.GetCurrentRoute()

	var transaction *bugtrack.Span
	var repanicked bool

	if created {
		requestCtx, transaction = bugtrack.StartSpan(
			requestCtx,
			fmt.Sprintf("%s %s", currentRoute.Method(), currentRoute.Path()),
			options...,
		)
		transaction.SetData("http.request.method", r.Method)
	}

	defer func() {
		if repanicked {
			// Code outside this middleware decides the response, if there is one.
			if created {
				transaction.Status = bugtrack.SpanStatusInternalError
				transaction.Finish()
			}
			return
		}
		status := ctx.GetStatusCode()
		if created {
			transaction.SetData("http.response.status_code", status)
			transaction.Status = bugtrack.HTTPtoSpanStatus(status)
			transaction.Finish()
		}
		if reportStatusIssue {
			route := currentRoute.Path()
			if route == "" {
				route = r.URL.Path
			}
			httpserver.ReportErrorStatus(r.Context(), r.Method, route, status)
		}
	}()

	r = r.WithContext(requestCtx)
	ctx.ResetRequest(r)
	scope.SetRequest(r)
	defer h.recoverWithBugTrack(r, &repanicked)
	ctx.Next()
}

func (h *handler) recoverWithBugTrack(r *http.Request, repanicked *bool) {
	if err := recover(); err != nil {
		// Let net/http abort the connection. Like net/http, don't match wrapped errors.
		if err == http.ErrAbortHandler {
			panic(err)
		}
		ctx := r.Context()
		eventID := bugtrack.Recover(ctx, err)
		if eventID != "" && h.waitForDelivery {
			util.FlushWithTimeout(bugtrack.ClientFromContext(ctx), h.timeout)
		}
		if h.repanic {
			*repanicked = true
			panic(err)
		}
	}
}
