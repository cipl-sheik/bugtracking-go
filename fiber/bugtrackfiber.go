package bugtrackfiber

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/utils"

	"github.com/cipl-sheik/bugtracking-go"
	"github.com/cipl-sheik/bugtracking-go/internal/debuglog"
	"github.com/cipl-sheik/bugtracking-go/internal/httpserver"
	"github.com/cipl-sheik/bugtracking-go/internal/util"
)

const (
	// sdkIdentifier is the identifier of the FastHTTP SDK.
	sdkIdentifier = "bugtrack.go.fiber"
)

type contextKey struct{}

type storedContext struct {
	ctx    context.Context
	cancel context.CancelFunc
	active bool
}

// Close lets Fiber release the request context after its error handler has run.
func (ctx *storedContext) Close() error {
	ctx.cancel()
	return nil
}

type handler struct {
	repanic         bool
	waitForDelivery bool
	timeout         time.Duration
}

type Options struct {
	// Repanic configures whether BugTrack should repanic after recovery, in most cases it should be set to false,
	// as fasthttp doesn't include its own Recovery handler.
	Repanic bool
	// WaitForDelivery configures whether you want to block the request before moving forward with the response.
	// Because fasthttp doesn't include its own Recovery handler, it will restart the application,
	// and event won't be delivered otherwise.
	WaitForDelivery bool
	// Timeout for the event delivery requests.
	Timeout time.Duration
}

// New returns a handler struct which satisfies Fiber's middleware interface.
func New(options Options) fiber.Handler {
	if options.Timeout == 0 {
		options.Timeout = bugtrack.DefaultFlushTimeout
	}

	return (&handler{
		repanic:         options.Repanic,
		timeout:         options.Timeout,
		waitForDelivery: options.WaitForDelivery,
	}).handle
}

func (h *handler) handle(ctx *fiber.Ctx) (err error) {
	savedCtx := ctx.UserContext()
	previous, _ := ctx.Locals(contextKey{}).(*storedContext)
	created := bugtrack.SpanFromContext(savedCtx) == nil
	reportStatusIssue := !httpserver.Nested(savedCtx)
	requestCtx, cancel := context.WithCancel(savedCtx)
	storedCtx := &storedContext{ctx: requestCtx, cancel: cancel, active: true}
	ctx.Locals(contextKey{}, storedCtx)
	// Keep the outer closer registered; its cancellation reaches nested contexts.
	defer func() {
		storedCtx.active = false
		if previous != nil {
			ctx.Locals(contextKey{}, previous)
		}
	}()
	defer func() {
		if ctx.Context().LastTimeoutErrorResponse() != nil {
			cancel()
		}
	}()
	defer func() { ctx.SetUserContext(savedCtx) }()
	requestCtx, scope := bugtrack.WithScope(requestCtx)

	bugtrack.ClientFromContext(requestCtx).SetSDKIdentifier(sdkIdentifier)

	r := convert(ctx)
	transactionName := ctx.Path()
	transactionSource := bugtrack.SourceURL

	options := []bugtrack.SpanOption{
		bugtrack.ContinueFromRequest(r),
		bugtrack.WithOpName("http.server"),
		bugtrack.WithTransactionSource(transactionSource),
		bugtrack.WithSpanOrigin(bugtrack.SpanOriginFiber),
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
		// Fiber v2 does not expose whether ctx.Route() originates from a middleware. We keep the
		// URL-based name (opposite to v3) because middlewares that short-circuits the handler chain can
		// otherwise replace the ctx.Route(). See https://github.com/cipl-sheik/bugtracking-go/issues/1361.
		if repanicked {
			// Code outside this middleware decides the response, if there is one.
			if created {
				transaction.Status = bugtrack.SpanStatusInternalError
				transaction.Finish()
			}
			return
		}
		status := ctx.Response().StatusCode()
		if err != nil {
			// The error handler runs after this middleware, so the response has no status yet.
			status = http.StatusInternalServerError
			if fiberErr, ok := errors.AsType[*fiber.Error](err); ok {
				status = fiberErr.Code
			}
		}
		if created {
			transaction.Status = bugtrack.HTTPtoSpanStatus(status)
			transaction.SetData("http.response.status_code", status)
			transaction.Finish()
		}
		if reportStatusIssue {
			httpserver.ReportErrorStatus(requestCtx, r.Method, ctx.Path(), status)
		}
	}()
	storedCtx.ctx = requestCtx
	ctx.SetUserContext(requestCtx)

	scope.SetRequest(r)
	scope.SetRequestBody(bytes.Clone(ctx.Request().Body()))
	defer h.recoverWithBugTrack(requestCtx, &repanicked)

	return ctx.Next()
}

func (h *handler) recoverWithBugTrack(requestCtx context.Context, repanicked *bool) {
	if err := recover(); err != nil {
		eventID := bugtrack.Recover(requestCtx, err)
		if eventID != "" && h.waitForDelivery {
			util.FlushWithTimeout(bugtrack.ClientFromContext(requestCtx), h.timeout)
		}
		if h.repanic {
			*repanicked = true
			panic(err)
		}
	}
}

// GetContext returns Fiber's current context while BugTrack middleware is active
// and its BugTrack context after the middleware unwinds.
func GetContext(ctx *fiber.Ctx) context.Context {
	if storedCtx, ok := ctx.Locals(contextKey{}).(*storedContext); ok && !storedCtx.active {
		return storedCtx.ctx
	}
	return ctx.UserContext()
}

func convert(ctx *fiber.Ctx) *http.Request {
	defer func() {
		if err := recover(); err != nil {
			debuglog.Printf("%v", err)
		}
	}()

	r := new(http.Request)

	r.Method = utils.CopyString(ctx.Method())

	uri := ctx.Request().URI()
	r.URL = &url.URL{Path: string(uri.Path())}
	r.URL.RawQuery = string(uri.QueryString())

	if parsedURL, err := url.Parse(fmt.Sprintf("%s://%s%s", uri.Scheme(), uri.Host(), uri.Path())); err == nil {
		r.URL = parsedURL
		r.URL.RawQuery = string(uri.QueryString())
	}

	host := utils.CopyString(ctx.Hostname())
	r.Host = host

	// Headers
	r.Header = make(http.Header)
	r.Header.Add("Host", host)

	ctx.Request().Header.VisitAll(func(key, value []byte) { //nolint:staticcheck // this is intentional to support older versions of fasthttp for fiber v2
		r.Header.Add(string(key), string(value))
	})

	// Cookies
	ctx.Request().Header.VisitAllCookie(func(key, value []byte) { //nolint:staticcheck // this is intentional to support older versions of fasthttp for fiber v2
		r.AddCookie(&http.Cookie{Name: string(key), Value: string(value)}) //nolint:gosec // G124: mirrors an inbound request cookie.
	})

	r.RemoteAddr = ctx.Context().RemoteAddr().String()

	return r
}
