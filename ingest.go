package bugtrack

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/cipl-sheik/bugtracking-go/protocol"
)

func resolveDSN(dsn, ingestURL, key string) string {
	dsn = strings.TrimSpace(dsn)
	ingestURL = strings.TrimSpace(ingestURL)
	key = strings.TrimSpace(key)
	if dsn != "" {
		if _, err := protocol.NewDsn(dsn); err == nil {
			return dsn
		}
		if built := dsnFromURLAndKey(dsn, key); built != "" {
			return built
		}
		if ingestURL == "" {
			return dsn
		}
	}
	if built := dsnFromURLAndKey(ingestURL, key); built != "" {
		return built
	}
	if ingestURL != "" {
		return ingestURL
	}
	return dsn
}

func dsnFromURLAndKey(ingestURL, key string) string {
	ingestURL = strings.TrimSpace(ingestURL)
	key = strings.TrimSpace(key)
	if ingestURL == "" || key == "" {
		return ""
	}

	parsed, err := url.Parse(ingestURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return ""
	}

	prefix := strings.TrimRight(parsed.EscapedPath(), "/")
	lower := strings.ToLower(prefix)
	for _, suffix := range []string{"/api/v1/ingest/batch", "/api/v1/ingest", "/api/v1/performance/transactions", "/api/bugtrack"} {
		if strings.HasSuffix(lower, suffix) {
			prefix = prefix[:len(prefix)-len(suffix)]
			break
		}
	}
	path := "/1"
	if prefix != "" && prefix != "/" {
		path = prefix + "/1"
	}
	return parsed.Scheme + "://" + url.User(key).String() + "@" + parsed.Host + path
}

func dsnOrigin(dsn *protocol.Dsn) string {
	host := dsn.GetHost()
	port := dsn.GetPort()
	defaultPort := 80
	if dsn.GetScheme() == "https" {
		defaultPort = 443
	}
	if port != 0 && port != defaultPort {
		host = net.JoinHostPort(host, strconv.Itoa(port))
	} else if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	return dsn.GetScheme() + "://" + host + strings.TrimRight(dsn.GetPath(), "/")
}

func ingestEndpoint(dsn *protocol.Dsn) string {
	return dsnOrigin(dsn) + "/api/v1/ingest"
}

func performanceEndpoint(dsn *protocol.Dsn) string {
	return dsnOrigin(dsn) + "/api/v1/performance/transactions"
}

func ingestRequestsFromEnvelope(ctx context.Context, dsn *protocol.Dsn, envelope *protocol.Envelope) ([]*http.Request, error) {
	var requests []*http.Request
	for _, item := range envelope.Items {
		if item == nil || item.Header == nil {
			continue
		}
		var (
			target string
			body   []byte
			err    error
		)
		switch item.Header.Type {
		case protocol.EnvelopeItemTypeEvent:
			body, err = eventToIngest(item.Payload)
			target = ingestEndpoint(dsn)
		case protocol.EnvelopeItemTypeTransaction:
			body, err = transactionToIngest(item.Payload)
			target = performanceEndpoint(dsn)
			if err == nil && body == nil {
				continue
			}
		default:
			continue
		}
		if err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-BugTrack-Key", dsn.GetPublicKey())
		if envelope.Header != nil && envelope.Header.Sdk != nil {
			req.Header.Set("User-Agent", envelope.Header.Sdk.Name+"/"+envelope.Header.Sdk.Version)
		}
		requests = append(requests, req)
	}
	return requests, nil
}

type sdkEventPayload struct {
	EventID     string          `json:"event_id"`
	Level       string          `json:"level"`
	Environment string          `json:"environment"`
	Platform    string          `json:"platform"`
	Release     string          `json:"release"`
	Transaction string          `json:"transaction"`
	Timestamp   json.RawMessage `json:"timestamp"`
	ServerName  string          `json:"server_name"`
	Message     string          `json:"message"`
	Exception   []sdkException  `json:"exception"`
	Threads     []sdkThread     `json:"threads"`
	Breadcrumbs any             `json:"breadcrumbs"`
	Request     any             `json:"request"`
	User        any             `json:"user"`
	Tags        any             `json:"tags"`
	Extra       any             `json:"extra"`
	Contexts    map[string]any  `json:"contexts"`
	SDK         *sdkInfoPayload `json:"sdk"`
}

type sdkException struct {
	Type       string         `json:"type"`
	Value      string         `json:"value"`
	Stacktrace *sdkStacktrace `json:"stacktrace"`
}

type sdkThread struct {
	Stacktrace *sdkStacktrace `json:"stacktrace"`
}

type sdkStacktrace struct {
	Frames []sdkFrame `json:"frames"`
}

type sdkFrame struct {
	Filename    string   `json:"filename"`
	Function    string   `json:"function"`
	Module      string   `json:"module"`
	Lineno      int      `json:"lineno"`
	Colno       int      `json:"colno"`
	AbsPath     string   `json:"abs_path"`
	ContextLine string   `json:"context_line"`
	PreContext  []string `json:"pre_context"`
	PostContext []string `json:"post_context"`
	InApp       bool     `json:"in_app"`
}

type sdkInfoPayload struct {
	Name         string   `json:"name"`
	Version      string   `json:"version"`
	Integrations []string `json:"integrations,omitempty"`
}

type ingestEvent struct {
	EventID     string          `json:"event_id,omitempty"`
	Level       string          `json:"level,omitempty"`
	Environment string          `json:"environment,omitempty"`
	Platform    string          `json:"platform,omitempty"`
	Release     string          `json:"release,omitempty"`
	Culprit     string          `json:"culprit,omitempty"`
	Timestamp   string          `json:"timestamp,omitempty"`
	Transaction string          `json:"transaction,omitempty"`
	TraceID     string          `json:"trace_id,omitempty"`
	ServerName  string          `json:"server_name,omitempty"`
	Exception   ingestException `json:"exception"`
	Stacktrace  []ingestFrame   `json:"stacktrace,omitempty"`
	Breadcrumbs any             `json:"breadcrumbs,omitempty"`
	Request     any             `json:"request,omitempty"`
	Response    any             `json:"response,omitempty"`
	User        any             `json:"user,omitempty"`
	Runtime     any             `json:"runtime,omitempty"`
	Tags        any             `json:"tags,omitempty"`
	Extra       any             `json:"extra,omitempty"`
	SDK         *sdkInfoPayload `json:"sdk,omitempty"`
}

type ingestException struct {
	Type     string `json:"type"`
	Message  string `json:"message"`
	File     string `json:"file,omitempty"`
	Line     int    `json:"line,omitempty"`
	Function string `json:"function,omitempty"`
	Column   int    `json:"column,omitempty"`
}

type ingestFrame struct {
	Filename    string   `json:"filename,omitempty"`
	Function    string   `json:"function,omitempty"`
	Module      string   `json:"module,omitempty"`
	Lineno      int      `json:"lineno,omitempty"`
	Colno       int      `json:"colno,omitempty"`
	AbsPath     string   `json:"abs_path,omitempty"`
	ContextLine string   `json:"context_line,omitempty"`
	PreContext  []string `json:"pre_context,omitempty"`
	PostContext []string `json:"post_context,omitempty"`
	InApp       bool     `json:"in_app"`
}

func eventToIngest(payload []byte) ([]byte, error) {
	var event sdkEventPayload
	if err := json.Unmarshal(payload, &event); err != nil {
		return nil, err
	}

	frames := eventFrames(event)
	var top *sdkFrame
	if len(frames) > 0 {
		top = &frames[len(frames)-1]
	}

	level := event.Level
	if level == "" {
		level = "error"
	}
	exType := "Error"
	if level == "info" {
		exType = "Message"
	}
	message := event.Message
	if len(event.Exception) > 0 {
		primary := event.Exception[len(event.Exception)-1]
		if primary.Type != "" {
			exType = primary.Type
		}
		if primary.Value != "" {
			message = primary.Value
		}
	}
	if message == "" {
		message = event.Transaction
	}
	if message == "" {
		message = "Error"
	}

	platform := event.Platform
	if platform == "" {
		platform = "go"
	}

	out := ingestEvent{
		EventID:     ingestEventID(event.EventID),
		Level:       level,
		Environment: event.Environment,
		Platform:    platform,
		Release:     event.Release,
		Culprit:     event.Transaction,
		Timestamp:   ingestTimestamp(event.Timestamp),
		Transaction: event.Transaction,
		TraceID:     contextString(event.Contexts, "trace", "trace_id"),
		ServerName:  event.ServerName,
		Exception: ingestException{
			Type:    exType,
			Message: message,
		},
		Stacktrace:  mapFrames(frames),
		Breadcrumbs: event.Breadcrumbs,
		Request:     event.Request,
		User:        event.User,
		Tags:        event.Tags,
		Extra:       event.Extra,
		SDK:         event.SDK,
	}
	if event.Contexts != nil {
		out.Response = event.Contexts["response"]
		if runtime := event.Contexts["runtime"]; runtime != nil {
			out.Runtime = runtime
		} else {
			out.Runtime = event.Contexts["os"]
		}
		if out.Extra == nil {
			out.Extra = event.Contexts
		}
	}
	if top != nil {
		out.Exception.File = firstNonEmpty(top.Filename, top.AbsPath)
		out.Exception.Line = top.Lineno
		out.Exception.Function = top.Function
		out.Exception.Column = top.Colno
		if out.Culprit == "" {
			out.Culprit = top.Function
		}
	}
	return json.Marshal(out)
}

type sdkTransactionPayload struct {
	EventID      string          `json:"event_id"`
	Transaction  string          `json:"transaction"`
	Start        json.RawMessage `json:"start_timestamp"`
	Timestamp    json.RawMessage `json:"timestamp"`
	Environment  string          `json:"environment"`
	Release      string          `json:"release"`
	Request      map[string]any  `json:"request"`
	Tags         any             `json:"tags"`
	Contexts     map[string]any  `json:"contexts"`
	Spans        []sdkSpan       `json:"spans"`
	Measurements any             `json:"measurements"`
}

type sdkSpan struct {
	SpanID       string          `json:"span_id"`
	ParentSpanID string          `json:"parent_span_id"`
	Op           string          `json:"op"`
	Description  string          `json:"description"`
	Status       string          `json:"status"`
	Data         any             `json:"data"`
	Start        json.RawMessage `json:"start_timestamp"`
	Timestamp    json.RawMessage `json:"timestamp"`
}

func transactionToIngest(payload []byte) ([]byte, error) {
	var tx sdkTransactionPayload
	if err := json.Unmarshal(payload, &tx); err != nil {
		return nil, err
	}
	traceID := contextString(tx.Contexts, "trace", "trace_id")
	spanID := contextString(tx.Contexts, "trace", "span_id")
	if spanID == "" {
		spanID = strings.ReplaceAll(tx.EventID, "-", "")
	}
	if traceID == "" || spanID == "" || tx.Transaction == "" {
		return nil, nil
	}

	statusCode := contextInt(tx.Contexts, "response", "status_code")
	method := ""
	if tx.Request != nil {
		method, _ = tx.Request["method"].(string)
	}
	body := map[string]any{
		"trace_id":         trimLen(traceID, 64),
		"transaction_id":   trimLen(strings.ReplaceAll(spanID, "-", ""), 64),
		"transaction_name": trimLen(tx.Transaction, 255),
		"operation":        contextString(tx.Contexts, "trace", "op"),
		"duration_ms":      durationMS(tx.Start, tx.Timestamp),
		"status":           firstNonEmpty(contextString(tx.Contexts, "trace", "status"), "ok"),
		"environment":      tx.Environment,
		"release":          tx.Release,
		"http_method":      method,
		"measurements":     tx.Measurements,
		"tags":             tx.Tags,
		"started_at":       ingestTimestamp(tx.Start),
		"ended_at":         ingestTimestamp(tx.Timestamp),
	}
	if statusCode != 0 {
		body["http_status_code"] = statusCode
	}
	if len(tx.Spans) > 200 {
		tx.Spans = tx.Spans[:200]
	}
	spans := make([]map[string]any, 0, len(tx.Spans))
	for _, span := range tx.Spans {
		if span.SpanID == "" {
			continue
		}
		spans = append(spans, map[string]any{
			"span_id":        trimLen(span.SpanID, 64),
			"parent_span_id": span.ParentSpanID,
			"operation":      firstNonEmpty(span.Op, "span"),
			"description":    span.Description,
			"duration_ms":    durationMS(span.Start, span.Timestamp),
			"status":         firstNonEmpty(span.Status, "ok"),
			"data":           span.Data,
			"started_at":     ingestTimestamp(span.Start),
			"ended_at":       ingestTimestamp(span.Timestamp),
		})
	}
	if len(spans) > 0 {
		body["spans"] = spans
	}
	return json.Marshal(body)
}

func eventFrames(event sdkEventPayload) []sdkFrame {
	if len(event.Exception) > 0 {
		primary := event.Exception[len(event.Exception)-1]
		if primary.Stacktrace != nil {
			return primary.Stacktrace.Frames
		}
	}
	if len(event.Threads) > 0 && event.Threads[0].Stacktrace != nil {
		return event.Threads[0].Stacktrace.Frames
	}
	return nil
}

func mapFrames(frames []sdkFrame) []ingestFrame {
	if len(frames) == 0 {
		return nil
	}
	out := make([]ingestFrame, 0, len(frames))
	for i := len(frames) - 1; i >= 0; i-- {
		frame := frames[i]
		out = append(out, ingestFrame{
			Filename:    firstNonEmpty(frame.Filename, frame.AbsPath),
			Function:    frame.Function,
			Module:      frame.Module,
			Lineno:      frame.Lineno,
			Colno:       frame.Colno,
			AbsPath:     frame.AbsPath,
			ContextLine: frame.ContextLine,
			PreContext:  frame.PreContext,
			PostContext: frame.PostContext,
			InApp:       frame.InApp,
		})
	}
	return out
}

func ingestEventID(id string) string {
	raw := strings.ReplaceAll(strings.ToLower(id), "-", "")
	if len(raw) != 32 {
		return ""
	}
	for _, c := range raw {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return ""
		}
	}
	return fmt.Sprintf("%s-%s-%s-%s-%s", raw[0:8], raw[8:12], raw[12:16], raw[16:20], raw[20:32])
}

func ingestTimestamp(raw json.RawMessage) string {
	if ts, ok := parseTimestamp(raw); ok {
		return ts.UTC().Format(time.RFC3339Nano)
	}
	return time.Now().UTC().Format(time.RFC3339Nano)
}

func durationMS(start, end json.RawMessage) int {
	startTime, okStart := parseTimestamp(start)
	endTime, okEnd := parseTimestamp(end)
	if !okStart || !okEnd {
		return 0
	}
	ms := int(endTime.Sub(startTime) / time.Millisecond)
	if ms < 0 {
		return 0
	}
	return ms
}

func parseTimestamp(raw json.RawMessage) (time.Time, bool) {
	if len(raw) == 0 {
		return time.Time{}, false
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		if ts, err := time.Parse(time.RFC3339Nano, text); err == nil {
			return ts, true
		}
		if ts, err := time.Parse(time.RFC3339, text); err == nil {
			return ts, true
		}
	}
	var seconds float64
	if err := json.Unmarshal(raw, &seconds); err == nil && seconds > 0 {
		sec := int64(seconds)
		nsec := int64((seconds - float64(sec)) * 1e9)
		return time.Unix(sec, nsec).UTC(), true
	}
	return time.Time{}, false
}

func contextString(contexts map[string]any, group, key string) string {
	if contexts == nil {
		return ""
	}
	values, _ := contexts[group].(map[string]any)
	text, _ := values[key].(string)
	return text
}

func contextInt(contexts map[string]any, group, key string) int {
	if contexts == nil {
		return 0
	}
	values, _ := contexts[group].(map[string]any)
	switch n := values[key].(type) {
	case float64:
		return int(n)
	case int:
		return n
	default:
		return 0
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func trimLen(value string, n int) string {
	if len(value) <= n {
		return value
	}
	return value[:n]
}
