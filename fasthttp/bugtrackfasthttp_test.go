package bugtrackfasthttp_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/cipl-sheik/bugtracking-go"
	bugtrackfasthttp "github.com/cipl-sheik/bugtracking-go/fasthttp"
	"github.com/cipl-sheik/bugtracking-go/internal/bugtracktest"
	"github.com/cipl-sheik/bugtracking-go/internal/testutils"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/stretchr/testify/require"
	"github.com/valyala/fasthttp"
	"github.com/valyala/fasthttp/fasthttputil"
)

func TestIntegration(t *testing.T) {
	largePayload := strings.Repeat("Large", 3*1024) // 15 KB

	exception := errors.New("unknown error")

	tests := []struct {
		Path            string
		Method          string
		Body            string
		ContentType     string
		WantStatus      int
		Handler         fasthttp.RequestHandler
		WantEvent       *bugtrack.Event
		WantTransaction *bugtrack.Transaction
	}{
		{
			Path: "/panic",
			Handler: func(ctx *fasthttp.RequestCtx) {
				bugtrackfasthttp.SetContext(context.Background(), ctx)
				panic("test")
			},
			WantStatus: 200,
			WantEvent: &bugtrack.Event{
				Level:   bugtrack.LevelFatal,
				Message: "test",
				Request: &bugtrack.Request{
					URL:    "http://example.com/panic",
					Method: http.MethodGet,
					Headers: map[string]string{
						"Host":       "example.com",
						"User-Agent": "fasthttp",
					},
				},
			},
			WantTransaction: &bugtrack.Transaction{
				Name: "GET /panic",
				Request: &bugtrack.Request{
					URL:    "http://example.com/panic",
					Method: http.MethodGet,
					Headers: map[string]string{
						"Host":       "example.com",
						"User-Agent": "fasthttp",
					},
				},
				TransactionInfo: &bugtrack.TransactionInfo{Source: "url"},
				Trace: bugtrack.TraceContext{
					Data: map[string]any{
						"http.request.method":       http.MethodGet,
						"http.response.status_code": http.StatusOK,
					},
					Op:     "http.server",
					Status: bugtrack.SpanStatusOK,
				},
			},
		},
		{
			Path:        "/post",
			Method:      http.MethodPost,
			WantStatus:  200,
			Body:        `{"safe":"value"}`,
			ContentType: "application/json",
			Handler: func(ctx *fasthttp.RequestCtx) {
				bugtrack.CaptureMessage(bugtrackfasthttp.GetContext(ctx), "post: "+string(ctx.Request.Body()))
			},
			WantEvent: &bugtrack.Event{
				Level:   bugtrack.LevelInfo,
				Message: `post: {"safe":"value"}`,
				Request: &bugtrack.Request{
					URL:    "http://example.com/post",
					Method: http.MethodPost,
					Data:   `{"safe":"value"}`,
					Headers: map[string]string{
						"Content-Type": "application/json",
						"Host":         "example.com",
						"User-Agent":   "fasthttp",
					},
				},
			},
			WantTransaction: &bugtrack.Transaction{
				Name: "POST /post",
				Request: &bugtrack.Request{
					URL:    "http://example.com/post",
					Method: http.MethodPost,
					Data:   `{"safe":"value"}`,
					Headers: map[string]string{
						"Content-Type": "application/json",
						"Host":         "example.com",
						"User-Agent":   "fasthttp",
					},
				},
				TransactionInfo: &bugtrack.TransactionInfo{Source: "url"},
				Trace: bugtrack.TraceContext{
					Data: map[string]any{
						"http.request.method":       http.MethodPost,
						"http.response.status_code": http.StatusOK,
					},
					Op:     "http.server",
					Status: bugtrack.SpanStatusOK,
				},
			},
		},
		{
			Path: "/get",
			Handler: func(ctx *fasthttp.RequestCtx) {
				bugtrack.CaptureMessage(bugtrackfasthttp.GetContext(ctx), http.MethodGet)
			},
			WantStatus: 200,
			WantEvent: &bugtrack.Event{
				Level:   bugtrack.LevelInfo,
				Message: http.MethodGet,
				Request: &bugtrack.Request{
					URL:    "http://example.com/get",
					Method: http.MethodGet,
					Headers: map[string]string{
						"Host":       "example.com",
						"User-Agent": "fasthttp",
					},
				},
			},
			WantTransaction: &bugtrack.Transaction{
				Name: "GET /get",
				Request: &bugtrack.Request{
					URL:    "http://example.com/get",
					Method: http.MethodGet,
					Headers: map[string]string{
						"Host":       "example.com",
						"User-Agent": "fasthttp",
					},
				},
				TransactionInfo: &bugtrack.TransactionInfo{Source: "url"},
				Trace: bugtrack.TraceContext{
					Data: map[string]any{
						"http.request.method":       http.MethodGet,
						"http.response.status_code": http.StatusOK,
					},
					Op:     "http.server",
					Status: bugtrack.SpanStatusOK,
				},
			},
		},
		{
			Path:       "/post/large",
			Method:     http.MethodPost,
			Body:       largePayload,
			WantStatus: 200,
			Handler: func(ctx *fasthttp.RequestCtx) {
				bugtrack.CaptureMessage(bugtrackfasthttp.GetContext(ctx), fmt.Sprintf("post: %d KB", len(ctx.Request.Body())/1024))
			},
			WantEvent: &bugtrack.Event{
				Level:   bugtrack.LevelInfo,
				Message: "post: 15 KB",
				Request: &bugtrack.Request{
					URL:    "http://example.com/post/large",
					Method: http.MethodPost,
					// Actual request body omitted because too large.
					Data: "",
					Headers: map[string]string{
						"Host":       "example.com",
						"User-Agent": "fasthttp",
					},
				},
			},
			WantTransaction: &bugtrack.Transaction{
				Name: "POST /post/large",
				Request: &bugtrack.Request{
					URL:    "http://example.com/post/large",
					Method: http.MethodPost,
					Data:   "",
					Headers: map[string]string{
						"Host":       "example.com",
						"User-Agent": "fasthttp",
					},
				},
				TransactionInfo: &bugtrack.TransactionInfo{Source: "url"},
				Trace: bugtrack.TraceContext{
					Data: map[string]any{
						"http.request.method":       http.MethodPost,
						"http.response.status_code": http.StatusOK,
					},
					Op:     "http.server",
					Status: bugtrack.SpanStatusOK,
				},
			},
		},
		{
			Path:        "/post/body-ignored",
			Method:      http.MethodPost,
			Body:        `{"safe":"body ignored"}`,
			ContentType: "application/json",
			WantStatus:  200,
			Handler: func(ctx *fasthttp.RequestCtx) {
				bugtrack.CaptureMessage(bugtrackfasthttp.GetContext(ctx), "body ignored")
			},
			WantEvent: &bugtrack.Event{
				Level:   bugtrack.LevelInfo,
				Message: "body ignored",
				Request: &bugtrack.Request{
					URL:    "http://example.com/post/body-ignored",
					Method: http.MethodPost,
					// Actual request body included because fasthttp always
					// reads full request body.
					Data: `{"safe":"body ignored"}`,
					Headers: map[string]string{
						"Content-Type": "application/json",
						"Host":         "example.com",
						"User-Agent":   "fasthttp",
					},
				},
			},
			WantTransaction: &bugtrack.Transaction{
				Name: "POST /post/body-ignored",
				Request: &bugtrack.Request{
					URL:    "http://example.com/post/body-ignored",
					Method: http.MethodPost,
					Data:   `{"safe":"body ignored"}`,
					Headers: map[string]string{
						"Content-Type": "application/json",
						"Host":         "example.com",
						"User-Agent":   "fasthttp",
					},
				},
				TransactionInfo: &bugtrack.TransactionInfo{Source: "url"},
				Trace: bugtrack.TraceContext{
					Data: map[string]any{
						"http.request.method":       http.MethodPost,
						"http.response.status_code": http.StatusOK,
					},
					Op:     "http.server",
					Status: bugtrack.SpanStatusOK,
				},
			},
		},
		{
			Path:   "/post/error-handler",
			Method: "POST",
			Handler: func(ctx *fasthttp.RequestCtx) {
				bugtrack.CaptureError(bugtrackfasthttp.GetContext(ctx), exception)
			},
			WantStatus: 200,
			WantEvent: &bugtrack.Event{
				Level: bugtrack.LevelError,
				Exception: []bugtrack.Exception{
					{
						Value: exception.Error(),
						Type:  reflect.TypeOf(exception).String(),
					},
				},
				Request: &bugtrack.Request{
					URL:    "http://example.com/post/error-handler",
					Method: "POST",
					Headers: map[string]string{
						"Content-Length": "0",
						"Host":           "example.com",
						"User-Agent":     "fasthttp",
					},
				},
			},
			WantTransaction: &bugtrack.Transaction{
				Name: "POST /post/error-handler",
				Request: &bugtrack.Request{
					URL:    "http://example.com/post/error-handler",
					Method: http.MethodPost,
					Headers: map[string]string{
						"Host":           "example.com",
						"User-Agent":     "fasthttp",
						"Content-Length": "0",
					},
				},
				TransactionInfo: &bugtrack.TransactionInfo{Source: "url"},
				Trace: bugtrack.TraceContext{
					Data: map[string]any{
						"http.request.method":       http.MethodPost,
						"http.response.status_code": http.StatusOK,
					},
					Op:     "http.server",
					Status: bugtrack.SpanStatusOK,
				},
			},
		},
	}

	eventsCh := make(chan *bugtrack.Event, len(tests)*2)
	transactionsCh := make(chan *bugtrack.Transaction, len(tests))
	err := bugtrack.Init(bugtrack.ClientOptions{
		TracesSampleRate: new(1.0),
		DataCollection:   &bugtrack.DataCollection{},
		BeforeSend: func(event *bugtrack.Event, _ *bugtrack.EventHint) *bugtrack.Event {
			eventsCh <- event
			return event
		},
		BeforeSendTransaction: func(tx *bugtrack.Transaction, _ *bugtrack.EventHint) *bugtrack.Transaction {
			transactionsCh <- tx
			return tx
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	bugtrackHandler := bugtrackfasthttp.New(bugtrackfasthttp.Options{})
	ln := fasthttputil.NewInmemoryListener()
	handler := func(ctx *fasthttp.RequestCtx) {
		for _, tt := range tests {
			if string(ctx.Path()) == tt.Path {
				tt.Handler(ctx)
				return
			}
		}
		t.Errorf("Unhandled request: %#v", ctx)
	}
	done := make(chan struct{})
	go func() {
		if err := fasthttp.Serve(ln, bugtrackHandler.Handle(handler)); err != nil {
			t.Errorf("error in Serve: %s", err)
		}
		close(done)
	}()

	c := &fasthttp.Client{
		Dial: func(_ string) (net.Conn, error) {
			return ln.Dial()
		},
		ReadTimeout:  time.Second,
		WriteTimeout: time.Second,
	}

	var wantEvents []*bugtrack.Event
	var wantTransactions []*bugtrack.Transaction
	var wantCodes []bugtrack.SpanStatus
	for _, tt := range tests {
		wantEvents = append(wantEvents, tt.WantEvent)
		wantTransactions = append(wantTransactions, tt.WantTransaction)
		wantCodes = append(wantCodes, bugtrack.HTTPtoSpanStatus(tt.WantStatus))
		req, res := fasthttp.AcquireRequest(), fasthttp.AcquireResponse()
		req.SetHost("example.com")
		req.URI().SetPath(tt.Path)
		req.Header.SetMethod(tt.Method)
		req.SetBodyString(tt.Body)
		if tt.ContentType != "" {
			req.Header.SetContentType(tt.ContentType)
		}
		if err := c.Do(req, res); err != nil {
			t.Fatalf("Request %q failed: %s", tt.Path, err)
		}
		if res.StatusCode() != http.StatusOK {
			t.Errorf("Status code = %d", res.StatusCode())
		}
	}

	if ok := testutils.FlushWithTimeout(bugtrack.ClientFromContext(context.Background()), testutils.FlushTimeout()); !ok {
		t.Fatal("bugtrack.Flush timed out")
	}

	close(eventsCh)
	var gotEvents []*bugtrack.Event
	for e := range eventsCh {
		gotEvents = append(gotEvents, e)
	}

	opts := cmp.Options{
		cmpopts.IgnoreFields(
			bugtrack.Event{},
			"Contexts", "EventID", "Platform", "Modules",
			"Release", "Sdk", "ServerName", "Tags", "Timestamp", "Fingerprint",
			"sdkMetaData",
		),
		cmpopts.IgnoreFields(
			bugtrack.Exception{},
			"Stacktrace",
		),
		cmpopts.IgnoreMapEntries(func(k string, _ string) bool {
			// fasthttp changed Content-Length behavior in
			// https://github.com/valyala/fasthttp/commit/097fa05a697fc638624a14ab294f1336da9c29b0.
			// fasthttp changed Content-Type behavior in
			// https://github.com/valyala/fasthttp/commit/ffa0cabed8199819e372ebd2c739998914150ff2.
			// Since the specific values of those headers are not
			// important from the perspective of bugtrack-go, we
			// ignore them.
			return k == "Content-Length" || k == "Content-Type"
		}),
	}
	if diff := cmp.Diff(wantEvents, gotEvents, opts); diff != "" {
		t.Fatalf("Events mismatch (-want +gotEvents):\n%s", diff)
	}

	close(transactionsCh)
	var gotTransactions []*bugtrack.Transaction
	var gotCodes []bugtrack.SpanStatus

	for e := range transactionsCh {
		gotTransactions = append(gotTransactions, e)
		gotCodes = append(gotCodes, e.Trace.Status)
	}

	optstrans := cmp.Options{
		cmpopts.IgnoreFields(
			bugtrack.Transaction{},
			"Contexts", "EventID", "Platform",
			"Release", "Sdk", "ServerName",
			"StartTime", "EndTime", "Spans",
		),
		cmpopts.IgnoreFields(
			bugtrack.TraceContext{},
			"TraceID", "SpanID", "Origin",
		),
		cmpopts.IgnoreFields(
			bugtrack.Request{},
			"Env",
		),
		cmpopts.IgnoreFields(
			bugtrack.Exception{},
			"Stacktrace",
		),
		cmpopts.IgnoreMapEntries(func(k string, _ string) bool {
			// fasthttp changed Content-Length behavior in
			// https://github.com/valyala/fasthttp/commit/097fa05a697fc638624a14ab294f1336da9c29b0.
			// fasthttp changed Content-Type behavior in
			// https://github.com/valyala/fasthttp/commit/ffa0cabed8199819e372ebd2c739998914150ff2.
			// Since the specific values of those headers are not
			// important from the perspective of bugtrack-go, we
			// ignore them.
			return k == "Content-Length" || k == "Content-Type"
		}),
	}
	if diff := cmp.Diff(wantTransactions, gotTransactions, optstrans); diff != "" {
		t.Fatalf("Transactions mismatch (-want +gotEvents):\n%s", diff)
	}

	if diff := cmp.Diff(wantCodes, gotCodes, cmp.Options{}); diff != "" {
		t.Fatalf("Transaction status codes mismatch (-want +got):\n%s", diff)
	}

	ln.Close()
	<-done
}

func TestGetTransactionFromContext(t *testing.T) {
	err := bugtrack.Init(bugtrack.ClientOptions{
		TracesSampleRate: new(1.0),
	})
	if err != nil {
		t.Fatal(err)
	}

	tests := map[string]struct {
		useBugTrack bool
	}{
		"With Transaction":    {useBugTrack: true},
		"Without Transaction": {useBugTrack: false},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ln := fasthttputil.NewInmemoryListener()
			defer ln.Close()

			handler := func(ctx *fasthttp.RequestCtx) {
				scope := bugtrack.ScopeFromContext(bugtrackfasthttp.GetContext(ctx))
				if tc.useBugTrack && scope == nil {
					t.Error("expecting scope not to be nil")
				}
				span := bugtrack.SpanFromContext(bugtrackfasthttp.GetContext(ctx))
				if tc.useBugTrack && span == nil {
					t.Error("expecting span not to be nil")
				}
				if !tc.useBugTrack && span != nil {
					t.Error("expecting span to be nil")
				}
				ctx.SetStatusCode(200)
			}

			var finalHandler fasthttp.RequestHandler
			if tc.useBugTrack {
				bugtrackHandler := bugtrackfasthttp.New(bugtrackfasthttp.Options{})
				finalHandler = bugtrackHandler.Handle(handler)
			} else {
				finalHandler = handler
			}

			done := make(chan struct{})
			go func() {
				if err := fasthttp.Serve(ln, finalHandler); err != nil {
					t.Errorf("error in Serve: %s", err)
				}
				close(done)
			}()

			c := &fasthttp.Client{
				Dial: func(_ string) (net.Conn, error) {
					return ln.Dial()
				},
				ReadTimeout:  time.Second,
				WriteTimeout: time.Second,
			}

			req, res := fasthttp.AcquireRequest(), fasthttp.AcquireResponse()
			req.SetHost("example.com")
			req.URI().SetPath("/")
			req.Header.SetMethod(http.MethodGet)

			if err := c.Do(req, res); err != nil {
				t.Fatalf("Request failed: %s", err)
			}
			if res.StatusCode() != http.StatusOK {
				t.Errorf("Status code = %d", res.StatusCode())
			}

			// Cleanup
			fasthttp.ReleaseRequest(req)
			fasthttp.ReleaseResponse(res)

			ln.Close()
			<-done
		})
	}
}

func TestRequestIsolation(t *testing.T) {
	t.Parallel()
	fixture := bugtracktest.NewFixture(t)
	prepare := func(ctx *fasthttp.RequestCtx) {
		ctx.Request.SetRequestURI("http://example.com/test")
		ctx.Request.Header.SetMethod(http.MethodGet)
	}
	handler := bugtrackfasthttp.New(bugtrackfasthttp.Options{}).Handle(func(*fasthttp.RequestCtx) {})

	reused := &fasthttp.RequestCtx{}
	prepare(reused)
	bugtrackfasthttp.SetContext(fixture.NewContext(context.Background()), reused)
	handler(reused)
	firstCtx := bugtrackfasthttp.GetContext(reused)

	handler(reused)
	secondCtx := bugtrackfasthttp.GetContext(reused)
	require.NotEqual(t, bugtrack.SpanFromContext(firstCtx).TraceID, bugtrack.SpanFromContext(secondCtx).TraceID)
	require.ErrorIs(t, firstCtx.Err(), context.Canceled)
	require.NoError(t, secondCtx.Err())

	ctx, scope := bugtrack.WithScope(context.Background())
	scope.SetTag("parent", "injected")
	parentCtx, parent := bugtrack.StartSpan(bugtrack.ContextWithClient(ctx, bugtrack.NewNoopClient()), "injected")
	defer parent.Finish()
	bugtrackfasthttp.SetContext(parentCtx, reused)
	handler(reused)
	thirdCtx := bugtrackfasthttp.GetContext(reused)
	require.ErrorIs(t, secondCtx.Err(), context.Canceled)
	require.Same(t, parent, bugtrack.TransactionFromContext(thirdCtx))
	require.Same(t, bugtrack.NewNoopClient(), bugtrack.ClientFromContext(thirdCtx))
	require.NoError(t, thirdCtx.Err())
	fixture.Client.CaptureMessage(thirdCtx, "injected parent")
	fixture.Flush()
	require.Equal(t, "injected", fixture.Events()[0].Tags["parent"])
	reused.ResetUserValues()
	require.ErrorIs(t, thirdCtx.Err(), context.Canceled)

	type nestedKey struct{}
	nestedRequest := &fasthttp.RequestCtx{}
	prepare(nestedRequest)
	bugtrackfasthttp.SetContext(context.WithValue(fixture.NewContext(context.Background()), nestedKey{}, "preserved"), nestedRequest)
	var outerCtx, innerCtx context.Context
	inner := bugtrackfasthttp.New(bugtrackfasthttp.Options{}).Handle(func(ctx *fasthttp.RequestCtx) {
		innerCtx = bugtrackfasthttp.GetContext(ctx)
	})
	outer := bugtrackfasthttp.New(bugtrackfasthttp.Options{}).Handle(func(ctx *fasthttp.RequestCtx) {
		outerCtx = bugtrackfasthttp.GetContext(ctx)
		bugtrackfasthttp.SetContext(outerCtx, ctx)
		inner(ctx)
	})
	outer(nestedRequest)
	require.Equal(t, "preserved", outerCtx.Value(nestedKey{}))
	require.Equal(t, "preserved", innerCtx.Value(nestedKey{}))
	require.Equal(t, bugtrack.SpanFromContext(outerCtx).TraceID, bugtrack.SpanFromContext(innerCtx).TraceID)
	require.NoError(t, outerCtx.Err())
	require.NoError(t, innerCtx.Err())
	nestedRequest.ResetUserValues()
	require.ErrorIs(t, outerCtx.Err(), context.Canceled)
	require.ErrorIs(t, innerCtx.Err(), context.Canceled)

	bugtracktest.CheckRequestIsolation(t, func() (context.Context, context.Context, error) {
		ctx := &fasthttp.RequestCtx{}
		prepare(ctx)
		bugtrackfasthttp.SetContext(fixture.NewContext(context.Background()), ctx)
		handler(ctx)
		requestCtx := bugtrackfasthttp.GetContext(ctx)
		ctx.ResetUserValues()
		return requestCtx, nil, nil
	})
}

// TestMalformedURLNoPanic verifies that malformed URLs don't cause panics
// when tracing is enabled.
func TestMalformedURLNoPanic(t *testing.T) {
	err := bugtrack.Init(bugtrack.ClientOptions{
		TracesSampleRate: new(1.0),
	})
	if err != nil {
		t.Fatal(err)
	}

	bugtrackHandler := bugtrackfasthttp.New(bugtrackfasthttp.Options{})

	handler := bugtrackHandler.Handle(func(ctx *fasthttp.RequestCtx) {
		ctx.SetStatusCode(fasthttp.StatusOK)
		ctx.SetBodyString("OK")
	})

	ctx := &fasthttp.RequestCtx{}
	ctx.Request.SetRequestURI("http://localhost/%zz")
	ctx.Request.Header.SetMethod("GET")
	ctx.Request.SetHost("localhost")
	ctx.Request.Header.Set("User-Agent", "fasthttp")

	handler(ctx)

	// Should complete successfully without panic
	if ctx.Response.StatusCode() != fasthttp.StatusOK {
		t.Errorf("Expected 200, got %d", ctx.Response.StatusCode())
	}
}
