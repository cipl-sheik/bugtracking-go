package bugtracknegroni

import (
	"net/http"
	"time"

	"github.com/cipl-sheik/bugtracking-go"
	"github.com/cipl-sheik/bugtracking-go/internal/httpserver"
	"github.com/cipl-sheik/bugtracking-go/internal/httputils"
	"github.com/cipl-sheik/bugtracking-go/internal/traceutils"
	"github.com/cipl-sheik/bugtracking-go/internal/util"
	"github.com/urfave/negroni/v3"
)

// The identifier of the Negroni SDK.
const sdkIdentifier = "bugtrack.go.negroni"

type handler struct {
	repanic         bool
	waitForDelivery bool
	timeout         time.Duration
}

type Options struct {
	// Repanic configures whether BugTrack should repanic after recovery, in most cases it should be set to true,
	// as negroni.Classic includes it's own Recovery middleware that handles http responses.
	Repanic bool
	// WaitForDelivery configures whether you want to block the request before moving forward with the response.
	// Because Negroni's default Recovery handler doesn't restart the application,
	// it's safe to either skip this option or set it to false.
	WaitForDelivery bool
	// Timeout for the event delivery requests.
	Timeout time.Duration
}

// New returns a handler struct which satisfies Negroni's middleware interface
// It can be used with New(), Use() or With() methods.
func New(options Options) negroni.Handler {
	if options.Timeout == 0 {
		options.Timeout = bugtrack.DefaultFlushTimeout
	}

	return &handler{
		repanic:         options.Repanic,
		timeout:         options.Timeout,
		waitForDelivery: options.WaitForDelivery,
	}
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request, next http.HandlerFunc) {
	created := bugtrack.SpanFromContext(r.Context()) == nil
	reportStatusIssue := !httpserver.Nested(r.Context())
	ctx, scope := bugtrack.WithScope(r.Context())

	bugtrack.ClientFromContext(ctx).SetSDKIdentifier(sdkIdentifier)

	options := []bugtrack.SpanOption{
		bugtrack.ContinueFromRequest(r),
		bugtrack.WithOpName("http.server"),
		bugtrack.WithTransactionSource(bugtrack.SourceURL),
		bugtrack.WithSpanOrigin(bugtrack.SpanOriginNegroni),
	}

	var transaction *bugtrack.Span
	var repanicked bool

	rw := httputils.NewWrapResponseWriter(w, r.ProtoMajor)

	if created {
		ctx, transaction = bugtrack.StartSpan(
			ctx,
			traceutils.GetHTTPSpanName(r),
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
		status := rw.Status()
		if created {
			transaction.Status = bugtrack.HTTPtoSpanStatus(status)
			transaction.SetData("http.response.status_code", status)
			transaction.Finish()
		}
		if reportStatusIssue {
			httpserver.ReportErrorStatus(r.Context(), r.Method, r.URL.Path, status)
		}
	}()

	r = r.WithContext(ctx)
	scope.SetRequest(r)
	defer h.recoverWithBugTrack(r, &repanicked)

	next(rw, r)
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

// PanicHandlerFunc can be used for Negroni's default Recovery middleware option called PanicHandlerFunc,
// which let you "plug-in" to its own handler.
func PanicHandlerFunc(info *negroni.PanicInformation) {
	ctx, scope := bugtrack.WithScope(info.Request.Context())
	request := info.Request.WithContext(ctx)
	scope.SetRequest(request)
	bugtrack.Recover(ctx, info.RecoveredPanic)
}
