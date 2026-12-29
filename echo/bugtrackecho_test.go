package bugtrackecho_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/cipl-sheik/bugtracking-go"
	bugtrackecho "github.com/cipl-sheik/bugtracking-go/echo"
	"github.com/cipl-sheik/bugtracking-go/internal/bugtracktest"
	"github.com/cipl-sheik/bugtracking-go/internal/testutils"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/labstack/echo/v5"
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
		Handler     echo.HandlerFunc

		WantEvent       *bugtrack.Event
		WantTransaction *bugtrack.Transaction
	}{
		{
			RequestPath: "/panic/1",
			RoutePath:   "/panic/:id",
			Method:      "GET",
			WantStatus:  200,
			Handler: func(_ *echo.Context) error {
				panic("test")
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
			WantTransaction: &bugtrack.Transaction{
				Name: "GET /panic/:id",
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
		},
		{
			RequestPath: "/404/1",
			RoutePath:   "",
			Method:      "GET",
			WantStatus:  404,
			Handler:     nil,
			WantEvent: &bugtrack.Event{
				Level:   bugtrack.LevelWarning,
				Message: "HTTP 404 Not Found",
				Request: &bugtrack.Request{
					URL:    "/404/1",
					Method: "GET",
					Headers: map[string]string{
						"Accept-Encoding": "gzip",
						"User-Agent":      "Go-http-client/1.1",
					},
				},
			},
			WantTransaction: &bugtrack.Transaction{
				Name: "GET /404/1",
				Request: &bugtrack.Request{
					URL:    "/404/1",
					Method: "GET",
					Headers: map[string]string{
						"Accept-Encoding": "gzip",
						"User-Agent":      "Go-http-client/1.1",
					},
				},
				TransactionInfo: &bugtrack.TransactionInfo{Source: "url"},
				Trace: bugtrack.TraceContext{
					Data: map[string]any{
						"http.request.method":       http.MethodGet,
						"http.response.status_code": http.StatusNotFound,
					},
					Op:     "http.server",
					Status: bugtrack.SpanStatusNotFound,
				}},
		},
		{
			RequestPath: "/post",
			RoutePath:   "/post",
			Method:      "POST",
			WantStatus:  200,
			Body:        `{"safe":"value"}`,
			ContentType: "application/json",
			Handler: func(c *echo.Context) error {
				body, err := io.ReadAll(c.Request().Body)
				if err != nil {
					t.Error(err)
				}
				bugtrack.CaptureMessage(c.Request().Context(), "post: "+string(body))
				return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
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
				}},
		},
		{
			RequestPath: "/get",
			RoutePath:   "/get",
			Method:      "GET",
			WantStatus:  200,
			Handler: func(c *echo.Context) error {
				bugtrack.CaptureMessage(c.Request().Context(), "get")
				return c.JSON(http.StatusOK, map[string]string{"status": "get"})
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
				}},
		},
		{
			RequestPath: "/post/large",
			RoutePath:   "/post/large",
			Method:      "POST",
			WantStatus:  200,
			Body:        largePayload,
			Handler: func(c *echo.Context) error {
				body, err := io.ReadAll(c.Request().Body)
				if err != nil {
					t.Error(err)
				}
				bugtrack.CaptureMessage(c.Request().Context(), fmt.Sprintf("post: %d KB", len(body)/1024))
				return nil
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
				}},
		},
		{
			RequestPath: "/post/body-ignored",
			RoutePath:   "/post/body-ignored",
			Method:      "POST",
			WantStatus:  200,
			Body:        "client sends, server ignores, SDK doesn't read",
			Handler: func(c *echo.Context) error {
				bugtrack.CaptureMessage(c.Request().Context(), "body ignored")
				return nil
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
				}},
		},
		{
			RequestPath: "/badreq",
			RoutePath:   "/badreq",
			Method:      "GET",
			WantStatus:  400,
			Handler: func(c *echo.Context) error {
				return c.JSON(http.StatusBadRequest, map[string]string{"status": "bad_request"})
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
				}},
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
		{
			RequestPath: "/error",
			RoutePath:   "/error",
			Method:      "GET",
			WantStatus:  500,
			Handler: func(*echo.Context) error {
				return errors.New("boom")
			},
			WantTransaction: &bugtrack.Transaction{
				Name: "GET /error",
				Request: &bugtrack.Request{
					URL:    "/error",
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
						"http.response.status_code": http.StatusInternalServerError,
					},
					Op:     "http.server",
					Status: bugtrack.SpanStatusInternalError,
				}},
			WantEvent: &bugtrack.Event{
				Level:   bugtrack.LevelError,
				Message: "HTTP 500 Internal Server Error",
				Request: &bugtrack.Request{
					URL:    "/error",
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
		TracesSampleRate:       new(1.0),
		DataCollection:         &bugtrack.DataCollection{},
		TraceIgnoreStatusCodes: make([][]int, 0), // don't ignore any status codes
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

	router := echo.New()
	router.Use(bugtrackecho.New(bugtrackecho.Options{}))

	for _, tt := range tests {
		if tt.Handler == nil {
			continue // no route to register (e.g. 404 case: path /404/1 must not exist)
		}
		switch tt.Method {
		case http.MethodGet:
			router.GET(tt.RoutePath, tt.Handler)
		case http.MethodPost:
			router.POST(tt.RoutePath, tt.Handler)
		}
	}

	srv := httptest.NewServer(router)
	defer srv.Close()

	c := srv.Client()
	c.Timeout = time.Second

	var want []*bugtrack.Event
	var wantTrans []*bugtrack.Transaction
	var wantCodes []bugtrack.SpanStatus

	for _, tt := range tests {
		if tt.WantEvent != nil && tt.WantEvent.Request != nil {
			wantRequest := tt.WantEvent.Request
			wantRequest.URL = srv.URL + wantRequest.URL
			wantRequest.Headers["Host"] = srv.Listener.Addr().String()
			want = append(want, tt.WantEvent)
		}

		wantTransaction := tt.WantTransaction.Request
		wantTransaction.URL = srv.URL + wantTransaction.URL
		wantTransaction.Headers["Host"] = srv.Listener.Addr().String()
		wantTrans = append(wantTrans, tt.WantTransaction)
		wantCodes = append(wantCodes, bugtrack.HTTPtoSpanStatus(tt.WantStatus))

		req, err := http.NewRequest(tt.Method, srv.URL+tt.RequestPath, strings.NewReader(tt.Body))
		if err != nil {
			t.Fatal(err)
		}
		if tt.ContentType != "" {
			req.Header.Set("Content-Type", tt.ContentType)
		}
		res, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != tt.WantStatus {
			t.Errorf("Status code = %d expected: %d", res.StatusCode, tt.WantStatus)
		}
		err = res.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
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
			"Release", "Sdk", "ServerName", "Tags", "Timestamp",
			"Fingerprint", "sdkMetaData",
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
	if diff := cmp.Diff(wantTrans, gott, optstrans); diff != "" {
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

	router := echo.New()
	router.GET("/with-span", func(c *echo.Context) error {
		requestCtx := bugtrackecho.GetContext(c)
		if requestCtx != c.Request().Context() {
			t.Error("GetContext did not return the request context")
		}
		scope := bugtrack.ScopeFromContext(requestCtx)
		if scope == nil {
			t.Error("expecting scope to not be nil")
		}
		span := bugtrack.SpanFromContext(requestCtx)
		if span == nil {
			t.Error("expecting span to not be nil")
		}
		return c.NoContent(http.StatusOK)
	}, bugtrackecho.New(bugtrackecho.Options{}))

	srv := httptest.NewServer(router)
	defer srv.Close()

	c := srv.Client()
	c.Timeout = time.Second

	req, err := http.NewRequest("GET", srv.URL+"/with-span", nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 200 {
		t.Errorf("Status code = %d expected: %d", res.StatusCode, 200)
	}
	err = res.Body.Close()
	if err != nil {
		t.Fatal(err)
	}

	if ok := testutils.FlushWithTimeout(bugtrack.ClientFromContext(context.Background()), testutils.FlushTimeout()); !ok {
		t.Fatal("bugtrack.Flush timed out")
	}
}

func TestUnwrapResponseError(t *testing.T) {
	ch := make(chan *bugtrack.Transaction, 1)
	if err := bugtrack.Init(bugtrack.ClientOptions{
		TracesSampleRate: new(1.0),
		BeforeSendTransaction: func(e *bugtrack.Transaction, _ *bugtrack.EventHint) *bugtrack.Transaction {
			ch <- e
			return e
		},
	}); err != nil {
		t.Fatal(err)
	}

	router := echo.New()
	router.Use(bugtrackecho.New(bugtrackecho.Options{}))
	// ResponseWriter that does not implement Unwrap(), so echo.UnwrapResponse() returns an error.
	router.GET("/unwrap-err", func(c *echo.Context) error {
		c.SetResponse(&struct{ http.ResponseWriter }{c.Response()})
		return c.JSON(http.StatusOK, "ok")
	})

	srv := httptest.NewServer(router)
	defer srv.Close()

	res, err := srv.Client().Get(srv.URL + "/unwrap-err")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", res.StatusCode)
	}

	if !testutils.FlushWithTimeout(bugtrack.ClientFromContext(context.Background()), testutils.FlushTimeout()) {
		t.Fatal("Flush timed out")
	}
	tx := <-ch

	if _, ok := tx.Trace.Data["http.response.status_code"]; ok {
		t.Errorf("when UnwrapResponse fails, expected no http.response.status_code to be set")
	}
}

func TestAbortHandler(t *testing.T) {
	fixture := bugtracktest.NewFixture(t)
	router := echo.New()
	router.Use(bugtrackecho.New(bugtrackecho.Options{}))
	router.GET("/", func(*echo.Context) error { panic(http.ErrAbortHandler) })

	defer func() {
		if diff := cmp.Diff(http.ErrAbortHandler, recover(), cmpopts.EquateErrors()); diff != "" {
			t.Errorf("Panic mismatch (-want +got):\n%s", diff)
		}
		fixture.Flush()
		if diff := cmp.Diff(0, len(fixture.Events())); diff != "" {
			t.Errorf("Event count mismatch (-want +got):\n%s", diff)
		}
	}()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	router.ServeHTTP(httptest.NewRecorder(), request.WithContext(fixture.NewContext(request.Context())))
}
