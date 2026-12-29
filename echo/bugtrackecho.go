package bugtrackecho

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/cipl-sheik/bugtracking-go"
	"github.com/cipl-sheik/bugtracking-go/internal/debuglog"
	"github.com/cipl-sheik/bugtracking-go/internal/httpserver"
	"github.com/cipl-sheik/bugtracking-go/internal/util"
	"github.com/labstack/echo/v5"
)

const (
	// sdkIdentifier is the identifier of the Echo SDK.
	sdkIdentifier = "bugtrack.go.echo"
)

type handler struct {
	repanic         bool
	waitForDelivery bool
	timeout         time.Duration
}

type Options struct {
	// Repanic configures whether BugTrack should repanic after recovery, in most cases it should be set to true,
	// as Echo includes its own Recover middleware that handles HTTP responses.
	Repanic bool
	// WaitForDelivery configures whether you want to block the request before moving forward with the response.
	// Because Echo's Recover handler doesn't restart the application,
	// it's safe to either skip this option or set it to false.
	WaitForDelivery bool
	// Timeout for the event delivery requests.
	Timeout time.Duration
}

// New returns a function that satisfies echo.HandlerFunc interface
// It can be used with Use() methods.
func New(options Options) echo.MiddlewareFunc {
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
func GetContext(ctx *echo.Context) context.Context {
	return ctx.Request().Context()
}

func (h *handler) handle(next echo.HandlerFunc) echo.HandlerFunc {
	return func(ctx *echo.Context) (err error) {
		r := ctx.Request()
		created := bugtrack.SpanFromContext(r.Context()) == nil
		reportStatusIssue := !httpserver.Nested(r.Context())
		requestCtx, scope := bugtrack.WithScope(r.Context())

		bugtrack.ClientFromContext(requestCtx).SetSDKIdentifier(sdkIdentifier)

		transactionName := r.URL.Path
		transactionSource := bugtrack.SourceURL

		if path := ctx.Path(); path != "" {
			transactionName = path
			transactionSource = bugtrack.SourceRoute
		}

		options := []bugtrack.SpanOption{
			bugtrack.ContinueFromRequest(r),
			bugtrack.WithOpName("http.server"),
			bugtrack.WithTransactionSource(transactionSource),
			bugtrack.WithSpanOrigin(bugtrack.SpanOriginEcho),
		}

		var transaction *bugtrack.Span
		var repanicked bool

		if created {
			requestCtx, transaction = bugtrack.StartSpan(
				requestCtx,
				fmt.Sprintf("%s %s", r.Method, transactionName),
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
			// The error handler runs after this middleware, so the response has no status yet.
			resp, status := echo.ResolveResponseStatus(ctx.Response(), err)
			if created {
				if resp == nil && err == nil {
					debuglog.Printf("bugtrackecho: unable to determine HTTP response status code")
				} else {
					transaction.Status = bugtrack.HTTPtoSpanStatus(status)
					transaction.SetData("http.response.status_code", status)
				}
				transaction.Finish()
			}
			if reportStatusIssue && (resp != nil || err != nil) {
				route := ctx.Path()
				if route == "" {
					route = r.URL.Path
				}
				httpserver.ReportErrorStatus(r.Context(), r.Method, route, status)
			}
		}()

		r = r.WithContext(requestCtx)
		ctx.SetRequest(r)
		scope.SetRequest(r)
		defer h.recoverWithBugTrack(r, &repanicked)

		return next(ctx)
	}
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
