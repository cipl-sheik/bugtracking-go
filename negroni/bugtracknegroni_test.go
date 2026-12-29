package bugtracknegroni_test

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/cipl-sheik/bugtracking-go"
	"github.com/cipl-sheik/bugtracking-go/internal/bugtracktest"
	"github.com/cipl-sheik/bugtracking-go/internal/testutils"
	bugtracknegroni "github.com/cipl-sheik/bugtracking-go/negroni"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/urfave/negroni/v3"
)

func TestIntegration(t *testing.T) {
	largePayload := strings.Repeat("Large", 3*1024) // 15 KB

	tests := []struct {
		Path        string
		Method      string
		Body        string
		ContentType string
		Handler     http.Handler

		WantStatus      int
		WantEvent       *bugtrack.Event
		WantTransaction *bugtrack.Transaction
	}{
		{
			Path: "/panic",
			Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				panic("test")
			}),

			WantStatus: http.StatusOK,
			WantEvent: &bugtrack.Event{
				Level:   bugtrack.LevelFatal,
				Message: "test",
				Request: &bugtrack.Request{
					URL:    "/panic",
					Method: "GET",
					Headers: map[string]string{
						"Accept-Encoding": "gzip",
						"User-Agent":      "Go-http-client/1.1",
					},
				},
			},
			WantTransaction: &bugtrack.Transaction{
				Name: "GET /panic",
				Request: &bugtrack.Request{
					URL:    "/panic",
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
						"http.response.status_code": http.StatusOK,
					},
					Op:     "http.server",
					Status: bugtrack.SpanStatusOK,
				},
			},
		},
		{
			Path:        "/post",
			Method:      "POST",
			Body:        `{"safe":"value"}`,
			ContentType: "application/json",
			Handler: http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				bugtrack.CaptureMessage(r.Context(), "post: "+string(body))
			}),

			WantStatus: http.StatusOK,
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
						"Accept-Encoding": "gzip",
						"Content-Length":  "16",
						"Content-Type":    "application/json",
						"User-Agent":      "Go-http-client/1.1",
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
				}},
		},
		{
			Path: "/get",
			Handler: http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				bugtrack.CaptureMessage(r.Context(), "get")
			}),

			WantStatus: http.StatusOK,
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
				TransactionInfo: &bugtrack.TransactionInfo{Source: "url"},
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
			Path:   "/post/large",
			Method: "POST",
			Body:   largePayload,
			Handler: http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				bugtrack.CaptureMessage(r.Context(), fmt.Sprintf("post: %d KB", len(body)/1024))
			}),

			WantStatus: http.StatusOK,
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
					// Actual request body omitted because too large.
					Data: "",
					Headers: map[string]string{
						"Accept-Encoding": "gzip",
						"Content-Length":  "15360",
						"User-Agent":      "Go-http-client/1.1",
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
				}},
		},
		{
			Path:   "/post/body-ignored",
			Method: "POST",
			Body:   "client sends, server ignores, SDK doesn't read",
			Handler: http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				bugtrack.CaptureMessage(r.Context(), "body ignored")
			}),

			WantStatus: http.StatusOK,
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
						"Content-Length":  "46",
						"User-Agent":      "Go-http-client/1.1",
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
				}},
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

	mux := http.NewServeMux()

	for _, tt := range tests {
		mux.Handle(tt.Path, tt.Handler)
	}

	recovery := negroni.NewRecovery()
	recovery.PanicHandlerFunc = bugtracknegroni.PanicHandlerFunc

	router := negroni.Classic()
	router.Use(recovery)
	router.Use(bugtracknegroni.New(bugtracknegroni.Options{}))
	router.UseHandler(mux)

	srv := httptest.NewServer(router)
	defer srv.Close()

	c := srv.Client()
	c.Timeout = time.Second

	var want []*bugtrack.Event
	var wantTrans []*bugtrack.Transaction
	var wantCodes []bugtrack.SpanStatus

	for _, tt := range tests {
		wantRequest := tt.WantEvent.Request
		wantRequest.URL = srv.URL + wantRequest.URL
		wantRequest.Headers["Host"] = srv.Listener.Addr().String()
		want = append(want, tt.WantEvent)

		wantTransaction := tt.WantTransaction.Request
		wantTransaction.URL = srv.URL + wantTransaction.URL
		wantTransaction.Headers["Host"] = srv.Listener.Addr().String()
		wantTrans = append(wantTrans, tt.WantTransaction)
		wantCodes = append(wantCodes, bugtrack.HTTPtoSpanStatus(tt.WantStatus))

		req, err := http.NewRequest(tt.Method, srv.URL+tt.Path, strings.NewReader(tt.Body))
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
		if res.StatusCode != http.StatusOK {
			t.Errorf("Status code = %d", res.StatusCode)
		}
		res.Body.Close()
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
	if diff := cmp.Diff(wantTrans, gott, optstrans); diff != "" {
		t.Fatalf("Transaction mismatch (-want +got):\n%s", diff)
	}

	if diff := cmp.Diff(wantCodes, statusCodes, cmp.Options{}); diff != "" {
		t.Fatalf("Transaction status codes mismatch (-want +got):\n%s", diff)
	}
}

func TestPanicHandlerFuncDoesNotReplaceRequest(t *testing.T) {
	t.Parallel()
	fixture := bugtracktest.NewFixture(t)
	request := httptest.NewRequest(http.MethodGet, "http://example.com/panic", nil).WithContext(fixture.NewContext(context.Background()))
	recovery := negroni.NewRecovery()
	recovery.Logger = log.New(io.Discard, "", 0)
	recovery.PrintStack = false
	var info *negroni.PanicInformation
	recovery.PanicHandlerFunc = func(recovered *negroni.PanicInformation) {
		info = recovered
		bugtracknegroni.PanicHandlerFunc(info)
	}
	recovery.ServeHTTP(httptest.NewRecorder(), request, func(http.ResponseWriter, *http.Request) {
		panic("test")
	})
	if info == nil || info.Request != request {
		t.Fatal("PanicHandlerFunc did not preserve the recovered request")
	}
	fixture.Flush()
	if got := len(fixture.Events()); got != 1 {
		t.Fatalf("captured events = %d, want 1", got)
	}
}

func TestAbortHandler(t *testing.T) {
	fixture := bugtracktest.NewFixture(t)
	router := negroni.New(bugtracknegroni.New(bugtracknegroni.Options{}))
	router.UseHandlerFunc(func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) })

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
