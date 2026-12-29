package bugtrackgin_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/cipl-sheik/bugtracking-go"
	bugtrackgin "github.com/cipl-sheik/bugtracking-go/gin"
	"github.com/cipl-sheik/bugtracking-go/internal/bugtracktest"
	"github.com/cipl-sheik/bugtracking-go/internal/testutils"
	"github.com/gin-gonic/gin"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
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
		Handler     gin.HandlerFunc

		WantEvent       *bugtrack.Event
		WantTransaction *bugtrack.Transaction
	}{
		{
			RequestPath: "/panic/1",
			RoutePath:   "/panic/:id",
			Method:      "GET",
			WantStatus:  200,
			Handler: func(_ *gin.Context) {
				panic("test")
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
				}},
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
		{
			RequestPath: "/404/1",
			RoutePath:   "",
			Method:      "GET",
			WantStatus:  404,
			Handler:     nil,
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
				},
			},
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
		},
		{
			RequestPath: "/post",
			RoutePath:   "/post",
			Method:      "POST",
			WantStatus:  200,
			Body:        `{"safe":"value"}`,
			ContentType: "application/json",
			Handler: func(c *gin.Context) {
				body, err := io.ReadAll(c.Request.Body)
				if err != nil {
					t.Error(err)
				}
				bugtrack.CaptureMessage(c.Request.Context(), "post: "+string(body))
				c.JSON(http.StatusOK, gin.H{"status": "ok"})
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
			Handler: func(c *gin.Context) {
				bugtrack.CaptureMessage(c.Request.Context(), "get")
				c.JSON(http.StatusOK, gin.H{"status": "get"})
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
			Handler: func(c *gin.Context) {
				body, err := io.ReadAll(c.Request.Body)
				if err != nil {
					t.Error(err)
				}
				bugtrack.CaptureMessage(c.Request.Context(), fmt.Sprintf("post: %d KB", len(body)/1024))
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
			Handler: func(c *gin.Context) {
				bugtrack.CaptureMessage(c.Request.Context(), "body ignored")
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
			Handler: func(c *gin.Context) {
				c.JSON(http.StatusBadRequest, gin.H{"status": "bad_request"})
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
			fmt.Println("BeforeSendTransaction")
			transactionsCh <- tx
			return tx
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.Use(bugtrackgin.New(bugtrackgin.Options{}))

	for _, tt := range tests {
		router.Handle(tt.Method, tt.RoutePath, tt.Handler)
	}

	srv := httptest.NewServer(router)
	defer srv.Close()

	c := srv.Client()
	c.Timeout = time.Second

	var want []*bugtrack.Event
	var wanttrans []*bugtrack.Transaction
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
		wanttrans = append(wanttrans, tt.WantTransaction)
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
	if diff := cmp.Diff(wanttrans, gott, optstrans); diff != "" {
		t.Fatalf("Transaction mismatch (-want +got):\n%s", diff)
	}

	if diff := cmp.Diff(wantCodes, statusCodes, cmp.Options{}); diff != "" {
		t.Fatalf("Transaction status codes mismatch (-want +got):\n%s", diff)
	}
}

func TestRequestContextState(t *testing.T) {
	if err := bugtrack.Init(bugtrack.ClientOptions{}); err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.Use(bugtrackgin.New(bugtrackgin.Options{}))
	router.GET("/", func(ctx *gin.Context) {
		requestCtx := ctx.Request.Context()
		if got := bugtrackgin.GetContext(ctx); got != requestCtx {
			t.Error("GetContext did not return the request context")
		}
		if scope := bugtrack.ScopeFromContext(requestCtx); scope == nil {
			t.Error("expecting scope to be not nil")
		}
		if span := bugtrack.SpanFromContext(requestCtx); span == nil {
			t.Error("expecting span to be not nil")
		}
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	router.ServeHTTP(recorder, request)
}

func TestAbortHandler(t *testing.T) {
	fixture := bugtracktest.NewFixture(t)
	router := gin.New()
	router.Use(bugtrackgin.New(bugtrackgin.Options{}))
	router.GET("/", func(*gin.Context) { panic(http.ErrAbortHandler) })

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
