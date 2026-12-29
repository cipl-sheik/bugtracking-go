package bugtrackiris_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	stdhttptest "net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/cipl-sheik/bugtracking-go"
	"github.com/cipl-sheik/bugtracking-go/internal/bugtracktest"
	"github.com/cipl-sheik/bugtracking-go/internal/testutils"
	bugtrackiris "github.com/cipl-sheik/bugtracking-go/iris"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/httptest"
)

func TestIntegration(t *testing.T) {
	largePayload := strings.Repeat("Large", 3*1024) // 15 KB

	tests := []struct {
		RequestPath string
		RoutePath   string
		Method      string
		WantStatus  int
		Body        string
		ContentType string
		Handler     iris.Handler

		WantEvent       *bugtrack.Event
		WantTransaction *bugtrack.Transaction
	}{
		{
			RequestPath: "/panic/1",
			RoutePath:   "/panic/{id}",
			Method:      "GET",
			WantStatus:  200,
			Handler: func(_ iris.Context) {
				panic("test")
			},
			WantTransaction: &bugtrack.Transaction{
				Name: "GET /panic/{id}",
				Request: &bugtrack.Request{
					URL:    "/panic/1",
					Method: "GET",
					Headers: map[string]string{
						"Accept-Encoding": "gzip",
						"User-Agent":      "Go-http-client/1.1",
					},
				},
				TransactionInfo: &bugtrack.TransactionInfo{Source: "route"},
				Trace: bugtrack.TraceContext{
					Data: map[string]any{
						"http.request.method":       http.MethodGet,
						"http.response.status_code": http.StatusOK,
					},
					Op:     "http.server",
					Status: bugtrack.SpanStatusOK,
				},
			},
			WantEvent: &bugtrack.Event{
				Level:   bugtrack.LevelFatal,
				Message: "test",
				Request: &bugtrack.Request{
					URL:    "/panic/1",
					Method: "GET",
					Headers: map[string]string{
						"Accept-Encoding": "gzip",
						"User-Agent":      "Go-http-client/1.1",
					},
				},
			},
		},
		// FIXME: Iris does not accept nil handler, therefore this 404 test case will be invalid.
		// {
		// 	RequestPath: "/404/1",
		// 	RoutePath:   "",
		// 	Method:      "GET",
		// 	WantStatus:  404,
		// 	Handler:     nil,
		// 	WantTransaction: &bugtrack.Transaction{
		// 		Level:       bugtrack.LevelInfo,
		// 		Type:        "transaction",
		// 		Transaction: "GET /404/1",
		// 		Request: &bugtrack.Request{
		// 			URL:    "/404/1",
		// 			Method: "GET",
		// 			Headers: map[string]string{
		// 				"Accept-Encoding": "gzip",
		// 				"User-Agent":      "Go-http-client/1.1",
		// 			},
		// 		},
		// 		TransactionInfo: &bugtrack.TransactionInfo{Source: "url"},
		// 		Extra:           map[string]interface{}{"http.request.method": string("GET")},
		// 	},
		// 	WantEvent: nil,
		// },
		{
			RequestPath: "/post",
			RoutePath:   "/post",
			Method:      "POST",
			WantStatus:  200,
			Body:        `{"safe":"value"}`,
			ContentType: "application/json",
			Handler: func(ctx iris.Context) {
				body, err := io.ReadAll(ctx.Request().Body)
				if err != nil {
					t.Error(err)
				}
				bugtrack.CaptureMessage(ctx.Request().Context(), "post: "+string(body))
				ctx.StatusCode(http.StatusOK)
				_ = ctx.JSON(map[string]any{"status": "ok"})
			},
			WantTransaction: &bugtrack.Transaction{
				Name: "POST /post",
				Request: &bugtrack.Request{
					URL:    "/post",
					Method: "POST",
					Data:   `{"safe":"value"}`,
					Headers: map[string]string{
						"Content-Length":  "16",
						"Content-Type":    "application/json",
						"Accept-Encoding": "gzip",
						"User-Agent":      "Go-http-client/1.1",
					},
				},
				TransactionInfo: &bugtrack.TransactionInfo{Source: "route"},
				Trace: bugtrack.TraceContext{
					Data: map[string]any{
						"http.request.method":       http.MethodPost,
						"http.response.status_code": http.StatusOK,
					},
					Op:     "http.server",
					Status: bugtrack.SpanStatusOK,
				},
			},
			WantEvent: &bugtrack.Event{
				Level:   bugtrack.LevelInfo,
				Message: `post: {"safe":"value"}`,
				Request: &bugtrack.Request{
					URL:    "/post",
					Method: "POST",
					Data:   `{"safe":"value"}`,
					Headers: map[string]string{
						"Accept-Encoding": "gzip",
						"Content-Length":  "16",
						"Content-Type":    "application/json",
						"User-Agent":      "Go-http-client/1.1",
					},
				},
			},
		},
		{
			RequestPath: "/get",
			RoutePath:   "/get",
			Method:      "GET",
			WantStatus:  200,
			Handler: func(ctx iris.Context) {
				bugtrack.CaptureMessage(ctx.Request().Context(), "get")
				ctx.StatusCode(http.StatusOK)
				_ = ctx.JSON(map[string]any{"status": "get"})
			},
			WantTransaction: &bugtrack.Transaction{
				Name: "GET /get",
				Request: &bugtrack.Request{
					URL:    "/get",
					Method: "GET",
					Headers: map[string]string{
						"Accept-Encoding": "gzip",
						"User-Agent":      "Go-http-client/1.1",
					},
				},
				TransactionInfo: &bugtrack.TransactionInfo{Source: "route"},
				Trace: bugtrack.TraceContext{
					Data: map[string]any{
						"http.request.method":       http.MethodGet,
						"http.response.status_code": http.StatusOK,
					},
					Op:     "http.server",
					Status: bugtrack.SpanStatusOK,
				},
			},
			WantEvent: &bugtrack.Event{
				Level:   bugtrack.LevelInfo,
				Message: "get",
				Request: &bugtrack.Request{
					URL:    "/get",
					Method: "GET",
					Headers: map[string]string{
						"Accept-Encoding": "gzip",
						"User-Agent":      "Go-http-client/1.1",
					},
				},
			},
		},
		{
			RequestPath: "/post/large",
			RoutePath:   "/post/large",
			Method:      "POST",
			WantStatus:  200,
			Body:        largePayload,
			Handler: func(ctx iris.Context) {
				body, err := io.ReadAll(ctx.Request().Body)
				if err != nil {
					t.Error(err)
				}
				bugtrack.CaptureMessage(ctx.Request().Context(), fmt.Sprintf("post: %d KB", len(body)/1024))
			},
			WantTransaction: &bugtrack.Transaction{
				Name: "POST /post/large",
				Request: &bugtrack.Request{
					URL:    "/post/large",
					Method: "POST",
					Headers: map[string]string{
						"Accept-Encoding": "gzip",
						"Content-Length":  strconv.Itoa(len(largePayload)),
						"User-Agent":      "Go-http-client/1.1",
					},
				},
				TransactionInfo: &bugtrack.TransactionInfo{Source: "route"},
				Trace: bugtrack.TraceContext{
					Data: map[string]any{
						"http.request.method":       http.MethodPost,
						"http.response.status_code": http.StatusOK,
					},
					Op:     "http.server",
					Status: bugtrack.SpanStatusOK,
				},
			},
			WantEvent: &bugtrack.Event{
				Level:   bugtrack.LevelInfo,
				Message: "post: 15 KB",
				Request: &bugtrack.Request{
					URL:    "/post/large",
					Method: "POST",
					// Actual request body omitted because too large.
					Data: "",
					Headers: map[string]string{
						"Accept-Encoding": "gzip",
						"Content-Length":  "15360",
						"User-Agent":      "Go-http-client/1.1",
					},
				},
			},
		},
		{
			RequestPath: "/post/body-ignored",
			RoutePath:   "/post/body-ignored",
			Method:      "POST",
			WantStatus:  200,
			Body:        "client sends, server ignores, SDK doesn't read",
			Handler: func(ctx iris.Context) {
				bugtrack.CaptureMessage(ctx.Request().Context(), "body ignored")
			},
			WantTransaction: &bugtrack.Transaction{
				Name: "POST /post/body-ignored",
				Request: &bugtrack.Request{
					URL:    "/post/body-ignored",
					Method: "POST",
					// Actual request body omitted because not read.
					Data: "",
					Headers: map[string]string{
						"Accept-Encoding": "gzip",
						"Content-Length":  strconv.Itoa(len("client sends, server ignores, SDK doesn't read")),
						"User-Agent":      "Go-http-client/1.1",
					},
				},
				TransactionInfo: &bugtrack.TransactionInfo{Source: "route"},
				Trace: bugtrack.TraceContext{
					Data: map[string]any{
						"http.request.method":       http.MethodPost,
						"http.response.status_code": http.StatusOK,
					},
					Op:     "http.server",
					Status: bugtrack.SpanStatusOK,
				},
			},
			WantEvent: &bugtrack.Event{
				Level:   bugtrack.LevelInfo,
				Message: "body ignored",
				Request: &bugtrack.Request{
					URL:    "/post/body-ignored",
					Method: "POST",
					// Actual request body omitted because not read.
					Data: "",
					Headers: map[string]string{
						"Accept-Encoding": "gzip",
						"Content-Length":  "46",
						"User-Agent":      "Go-http-client/1.1",
					},
				},
			},
		},
		{
			RequestPath: "/badreq",
			RoutePath:   "/badreq",
			Method:      "GET",
			WantStatus:  400,
			Handler: func(ctx iris.Context) {
				ctx.StatusCode(http.StatusBadRequest)
				_ = ctx.JSON(map[string]any{"status": "bad_request"})
			},
			WantTransaction: &bugtrack.Transaction{
				Name: "GET /badreq",
				Request: &bugtrack.Request{
					URL:    "/badreq",
					Method: "GET",
					Headers: map[string]string{
						"Accept-Encoding": "gzip",
						"User-Agent":      "Go-http-client/1.1",
					},
				},
				TransactionInfo: &bugtrack.TransactionInfo{Source: "route"},
				Trace: bugtrack.TraceContext{
					Data: map[string]any{
						"http.request.method":       http.MethodGet,
						"http.response.status_code": http.StatusBadRequest,
					},
					Op:     "http.server",
					Status: bugtrack.SpanStatusInvalidArgument,
				},
			},
			WantEvent: &bugtrack.Event{
				Level:   bugtrack.LevelWarning,
				Message: "HTTP 400 Bad Request",
				Request: &bugtrack.Request{
					URL:    "/badreq",
					Method: "GET",
					Headers: map[string]string{
						"Accept-Encoding": "gzip",
						"User-Agent":      "Go-http-client/1.1",
					},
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

	router := iris.New()
	router.Use(bugtrackiris.New(bugtrackiris.Options{}))

	for _, tt := range tests {
		if tt.Handler == nil {
			t.Logf("Handler is nil for %s %s", tt.Method, tt.RequestPath)
			continue
		}

		router.Handle(tt.Method, tt.RoutePath, tt.Handler)
	}

	srv := httptest.New(t, router, httptest.URL("http://example.com"))

	var want []*bugtrack.Event
	var wanttrans []*bugtrack.Transaction
	var wantCodes []bugtrack.SpanStatus
	for _, tt := range tests {
		if tt.WantEvent != nil && tt.WantEvent.Request != nil {
			wantRequest := tt.WantEvent.Request
			wantRequest.URL = "http://example.com" + wantRequest.URL
			wantRequest.Headers["Host"] = "example.com"
			want = append(want, tt.WantEvent)
		}
		wantTransaction := tt.WantTransaction.Request
		wantTransaction.URL = "http://example.com" + wantTransaction.URL
		wantTransaction.Headers["Host"] = "example.com"
		wanttrans = append(wanttrans, tt.WantTransaction)
		wantCodes = append(wantCodes, bugtrack.HTTPtoSpanStatus(tt.WantStatus))

		reqHeaders := map[string]string{
			"Accept-Encoding": "gzip",
			"User-Agent":      "Go-http-client/1.1",
		}

		if len(tt.Body) > 0 {
			reqHeaders["Content-Length"] = strconv.Itoa(len(tt.Body))
		}
		if tt.ContentType != "" {
			reqHeaders["Content-Type"] = tt.ContentType
		}

		res := srv.Request(tt.Method, tt.RequestPath).
			WithBytes([]byte(tt.Body)).
			WithHeaders(reqHeaders).
			Expect()

		res.Status(tt.WantStatus)
	}

	if ok := testutils.FlushWithTimeout(bugtrack.ClientFromContext(context.Background()), testutils.FlushTimeout()); !ok {
		t.Fatal("bugtrack.Flush timed out")
	}
	close(eventsCh)
	var got []*bugtrack.Event
	for e := range eventsCh {
		got = append(got, e)
	}
	opts := cmp.Options{
		cmpopts.IgnoreFields(
			bugtrack.Event{},
			"Contexts", "EventID", "Platform", "Modules",
			"Release", "Sdk", "ServerName", "Tags", "Timestamp", "Fingerprint",
			"sdkMetaData",
		),
		cmpopts.IgnoreFields(
			bugtrack.Request{},
			"Env",
		),
	}
	if diff := cmp.Diff(want, got, opts); diff != "" {
		t.Fatalf("Events mismatch (-want +got):\n%s", diff)
	}

	close(transactionsCh)
	var gott []*bugtrack.Transaction
	var statusCodes []bugtrack.SpanStatus
	for e := range transactionsCh {
		gott = append(gott, e)
		statusCodes = append(statusCodes, e.Trace.Status)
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
	}
	if diff := cmp.Diff(wanttrans, gott, optstrans); diff != "" {
		t.Fatalf("Transaction mismatch (-want +got):\n%s", diff)
	}

	if diff := cmp.Diff(wantCodes, statusCodes, cmp.Options{}); diff != "" {
		t.Fatalf("Transaction status codes mismatch (-want +got):\n%s", diff)
	}
}

func TestRequestContextState(t *testing.T) {
	err := bugtrack.Init(bugtrack.ClientOptions{
		TracesSampleRate: new(1.0),
	})
	if err != nil {
		t.Fatal(err)
	}

	router := iris.New()
	router.Use(bugtrackiris.New(bugtrackiris.Options{}))
	router.Get("/with-span", func(ctx iris.Context) {
		requestCtx := bugtrackiris.GetContext(ctx)
		if requestCtx != ctx.Request().Context() {
			t.Error("GetContext did not return the request context")
		}
		scope := bugtrack.ScopeFromContext(requestCtx)
		if scope == nil {
			t.Error("expecting scope to be not nil")
		}
		span := bugtrack.SpanFromContext(requestCtx)
		if span == nil {
			t.Error("expecting span to be not nil")
		}

		ctx.StatusCode(http.StatusOK)
	})

	srv := httptest.New(t, router)
	res := srv.Request(http.MethodGet, "/with-span").Expect()

	res.Status(http.StatusOK)

	if ok := testutils.FlushWithTimeout(bugtrack.ClientFromContext(context.Background()), testutils.FlushTimeout()); !ok {
		t.Fatal("bugtrack.Flush timed out")
	}
}

func TestAbortHandler(t *testing.T) {
	fixture := bugtracktest.NewFixture(t)
	router := iris.New()
	router.Use(bugtrackiris.New(bugtrackiris.Options{}))
	router.Get("/", func(iris.Context) { panic(http.ErrAbortHandler) })
	if err := router.Build(); err != nil {
		t.Fatal(err)
	}

	defer func() {
		if diff := cmp.Diff(http.ErrAbortHandler, recover(), cmpopts.EquateErrors()); diff != "" {
			t.Errorf("Panic mismatch (-want +got):\n%s", diff)
		}
		fixture.Flush()
		if diff := cmp.Diff(0, len(fixture.Events())); diff != "" {
			t.Errorf("Event count mismatch (-want +got):\n%s", diff)
		}
	}()
	request := stdhttptest.NewRequest(http.MethodGet, "/", nil)
	router.ServeHTTP(stdhttptest.NewRecorder(), request.WithContext(fixture.NewContext(request.Context())))
}
