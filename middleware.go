package bugtrack

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"sort"
	"strings"
)

// HTTPMiddleware reports a panic from next and then re-panics.
// It also reports responses whose final status is 400 through 599.
// The request map omits the query string and credential headers.
func (c *Client) HTTPMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		defer func() {
			recovered := recover()
			opts := []EventOption{
				WithRequest(RequestFields(r)),
				WithTransaction(TransactionName(r)),
			}
			if recovered != nil {
				status := sw.status
				if status < 400 || status > 599 {
					status = http.StatusInternalServerError
				}
				if c != nil {
					_, _ = c.CapturePanic(r.Context(), recovered, append(opts, WithResponseStatus(status))...)
				}
				panic(recovered)
			}
			if c != nil && sw.status >= 400 && sw.status <= 599 {
				_, _ = c.CaptureMessage(
					r.Context(),
					httpStatusMessage(sw.status),
					append(opts,
						WithLevel(statusLevel(sw.status)),
						WithResponseStatus(sw.status),
					)...,
				)
			}
		}()
		next.ServeHTTP(sw, r)
	})
}

func statusLevel(status int) string {
	if status >= 500 {
		return "error"
	}
	return "warning"
}

func httpStatusMessage(status int) string {
	text := http.StatusText(status)
	if text == "" {
		return fmt.Sprintf("HTTP %d", status)
	}
	return fmt.Sprintf("HTTP %d %s", status, text)
}

type statusWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (w *statusWriter) WriteHeader(status int) {
	if status >= 100 && status < 200 {
		w.ResponseWriter.WriteHeader(status)
		return
	}
	if w.wroteHeader {
		return
	}
	w.wroteHeader = true
	if status >= 100 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(body []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}

func (w *statusWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *statusWriter) Flush() {
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		if !w.wroteHeader {
			w.WriteHeader(http.StatusOK)
		}
		flusher.Flush()
	}
}

func (w *statusWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hijacker, ok := w.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, fmt.Errorf("bugtrack: response writer does not support hijacking")
	}
	return hijacker.Hijack()
}

func (w *statusWriter) Push(target string, opts *http.PushOptions) error {
	pusher, ok := w.ResponseWriter.(http.Pusher)
	if !ok {
		return http.ErrNotSupported
	}
	return pusher.Push(target, opts)
}

// TransactionName returns "METHOD /path" for an incoming request.
func TransactionName(r *http.Request) string {
	if r == nil || r.URL == nil {
		return ""
	}
	return strings.TrimSpace(r.Method + " " + r.URL.Path)
}

// RequestFields returns method, path, host, and headers safe to store.
// Query strings are omitted. Authorization, Cookie, and API key headers are omitted.
func RequestFields(r *http.Request) map[string]any {
	if r == nil || r.URL == nil {
		return nil
	}
	out := map[string]any{
		"method": r.Method,
		"url":    r.URL.Path,
	}
	if r.Host != "" {
		out["host"] = r.Host
	}
	if headers := scrubbedHeaders(r.Header); len(headers) > 0 {
		out["headers"] = headers
	}
	return out
}

func scrubbedHeaders(h http.Header) map[string]string {
	if len(h) == 0 {
		return nil
	}
	keys := make([]string, 0, len(h))
	for k := range h {
		if sensitiveHeader(k) {
			continue
		}
		keys = append(keys, k)
	}
	if len(keys) == 0 {
		return nil
	}
	sort.Strings(keys)
	if len(keys) > maxHeaders {
		keys = keys[:maxHeaders]
	}
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		out[k] = truncateBytes(strings.Join(h.Values(k), ","), maxHeaderValueLen)
	}
	return out
}

func sensitiveHeader(name string) bool {
	switch strings.ToLower(name) {
	case "authorization", "proxy-authorization", "cookie", "set-cookie", "x-bugtrack-key", "x-api-key":
		return true
	default:
		return false
	}
}
