// Package bugtrackhttpclient provides BugTrack integration for Requests modules to enable distributed tracing between services.
// It is compatible with `net/http.RoundTripper`.
//
//	import bugtrackhttpclient "github.com/cipl-sheik/bugtracking-go/httpclient"
//
//	roundTrippper := bugtrackhttpclient.NewBugTrackRoundTripper(nil, nil)
//	client := &http.Client{
//		Transport: roundTripper,
//	}
//
//	request, err := client.Do(request)
package bugtrackhttpclient

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/cipl-sheik/bugtracking-go"
	"github.com/cipl-sheik/bugtracking-go/internal/httputils"
	"github.com/cipl-sheik/bugtracking-go/internal/traceutils"
)

// BugTrackRoundTripTracerOption provides a specific type in which defines the option for BugTrackRoundTripper.
type BugTrackRoundTripTracerOption func(*BugTrackRoundTripper)

// WithTracePropagationTargets configures additional trace propagation targets URL for the RoundTripper.
// Does not support regex patterns.
func WithTracePropagationTargets(targets []string) BugTrackRoundTripTracerOption {
	return func(t *BugTrackRoundTripper) {
		if targets != nil && t.tracePropagationTargets == nil {
			t.tracePropagationTargets = []string{}
		}
		t.tracePropagationTargets = append(t.tracePropagationTargets, targets...)
	}
}

// NewBugTrackRoundTripper provides a wrapper to existing http.RoundTripper to have required span data and trace headers for outgoing HTTP requests.
//
//   - If `nil` is passed to `originalRoundTripper`, it will use http.DefaultTransport instead.
func NewBugTrackRoundTripper(originalRoundTripper http.RoundTripper, opts ...BugTrackRoundTripTracerOption) http.RoundTripper {
	if originalRoundTripper == nil {
		originalRoundTripper = http.DefaultTransport
	}

	t := &BugTrackRoundTripper{
		originalRoundTripper: originalRoundTripper,
	}

	for _, opt := range opts {
		if opt != nil {
			opt(t)
		}
	}

	return t
}

// BugTrackRoundTripper provides a http.RoundTripper implementation for BugTrack Requests module.
type BugTrackRoundTripper struct {
	originalRoundTripper http.RoundTripper

	tracePropagationTargets []string
}

func (s *BugTrackRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	ctx := request.Context()
	client := bugtrack.ClientFromContext(ctx)
	if !client.IsEnabled() {
		return s.originalRoundTripper.RoundTrip(request)
	}
	clientOptions := client.Options()
	propagate := s.shouldPropagate(request.URL.String(), clientOptions.TracePropagationTargets)

	// Only create the `http.client` span only if there is a parent span.
	parentSpan := bugtrack.SpanFromContext(ctx)
	if parentSpan == nil {
		if propagate {
			request = addTraceHeaders(ctx, request, clientOptions.PropagateTraceparent)
		}

		return s.originalRoundTripper.RoundTrip(request)
	}

	dc := bugtrack.DataCollection{}
	if clientOptions.DataCollection != nil {
		dc = *clientOptions.DataCollection
	}
	descriptionURL := url.URL{Scheme: request.URL.Scheme, Host: request.URL.Host, Path: request.URL.Path, RawPath: request.URL.RawPath}

	// An empty method means GET for client requests.
	method := cmp.Or(request.Method, http.MethodGet)
	ctx, span := bugtrack.StartSpan(ctx, fmt.Sprintf("%s %s", method, descriptionURL.String()), bugtrack.WithOpName("http.client"))
	defer span.Finish()

	if query := dc.FilterQueryString(request.URL.RawQuery); query != "" {
		span.SetData("http.query", "?"+query)
	}
	span.SetData("http.request.method", method)
	span.SetData("server.address", request.URL.Hostname())
	if port, err := strconv.Atoi(request.URL.Port()); err == nil {
		span.SetData("server.port", port)
	}
	for key, value := range filterOutgoingRequestHeaders(dc, request.Header) {
		span.SetData("http.request.header."+strings.ToLower(key), value)
	}
	if propagate {
		request = addTraceHeaders(ctx, request, clientOptions.PropagateTraceparent)
	} else {
		request = request.WithContext(ctx)
	}

	var requestBody *httputils.LimitedBuffer
	hasRequestBody := request.Body != nil && request.Body != http.NoBody
	if dc.CollectHTTPBody(bugtrack.BodyOutgoingRequest) && hasRequestBody && request.ContentLength <= httputils.MaxBodyBytes {
		requestBody = httputils.NewLimitedBuffer(httputils.MaxBodyBytes)
		request.Body = &httputils.ReadCloser{
			Reader: io.TeeReader(request.Body, requestBody),
			Closer: request.Body,
		}
	}

	response, err := s.originalRoundTripper.RoundTrip(request)
	if requestBody != nil && !requestBody.Overflow() && requestBody.Len() > 0 {
		span.SetData("http.request.body.data", dc.FilterHTTPBody(requestBody.Bytes(), request.Header.Get("Content-Type")))
	}
	if err != nil {
		span.Status = bugtrack.SpanStatusInternalError
		return response, err
	}

	if response != nil {
		span.Status = bugtrack.HTTPtoSpanStatus(response.StatusCode)
		span.SetData("http.response.status_code", response.StatusCode)
		if response.ContentLength >= 0 {
			span.SetData("http.response.body.size", response.ContentLength)
		}
		for key, value := range filterIncomingResponseHeaders(dc, response.Header) {
			span.SetData("http.response.header."+strings.ToLower(key), value)
		}
	}

	return response, err
}

func (s *BugTrackRoundTripper) shouldPropagate(requestURL string, clientTargets []string) bool {
	if clientTargets == nil && s.tracePropagationTargets == nil {
		return true
	}
	for _, target := range clientTargets {
		if strings.Contains(requestURL, target) {
			return true
		}
	}
	for _, target := range s.tracePropagationTargets {
		if strings.Contains(requestURL, target) {
			return true
		}
	}
	return false
}

func addTraceHeaders(ctx context.Context, request *http.Request, propagateTraceparent bool) *http.Request {
	trace, baggage, traceparent := traceutils.OutgoingHeaders(ctx, strings.Join(request.Header.Values(bugtrack.BugTrackBaggageHeader), ","), propagateTraceparent)
	if trace == "" {
		return request
	}
	request = request.Clone(ctx)
	if request.Header == nil {
		request.Header = make(http.Header)
	}
	request.Header.Set(bugtrack.BugTrackTraceHeader, trace)
	if baggage == "" {
		request.Header.Del(bugtrack.BugTrackBaggageHeader)
	} else {
		request.Header.Set(bugtrack.BugTrackBaggageHeader, baggage)
	}
	if propagateTraceparent {
		request.Header.Set(bugtrack.TraceparentHeader, traceparent)
	}
	return request
}

func filterOutgoingRequestHeaders(dc bugtrack.DataCollection, headers http.Header) map[string]string {
	return dc.FilterRequestHeaders(headerStringMap(headers, dc, "Cookie", dc.FilterCookies))
}

func filterIncomingResponseHeaders(dc bugtrack.DataCollection, headers http.Header) map[string]string {
	return dc.FilterResponseHeaders(headerStringMap(headers, dc, "Set-Cookie", dc.FilterSetCookies))
}

// headerStringMap flattens HTTP headers into a map. Cookie headers are parsed
// and filtered through the cookie collection settings via filterCookies
// before header filtering.
func headerStringMap(headers http.Header, dc bugtrack.DataCollection, cookieHeader string, filterCookies func([]string) string) map[string]string {
	if len(headers) == 0 {
		return nil
	}

	m := make(map[string]string, len(headers))
	for key, values := range headers {
		if len(values) == 0 {
			continue
		}

		value := strings.Join(values, ",")
		if strings.EqualFold(key, cookieHeader) {
			if !dc.CollectCookies() {
				continue
			}
			value = filterCookies(values)
			if value == "" {
				continue
			}
		}
		m[key] = value
	}
	return m
}
