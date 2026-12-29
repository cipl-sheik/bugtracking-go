package bugtrackzerolog

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"time"

	"github.com/buger/jsonparser"
	bugtrack "github.com/cipl-sheik/bugtracking-go"
	"github.com/cipl-sheik/bugtracking-go/internal/util"
	"github.com/rs/zerolog"
)

// A large portion of this implementation has been taken from https://github.com/archdx/zerolog-bugtrack/blob/master/writer.go

var (
	// ErrFlushTimeout is returned when the flush operation times out.
	ErrFlushTimeout = errors.New("bugtrackzerolog flush timeout")

	// levels maps zerolog levels to bugtrack levels.
	levelsMapping = map[zerolog.Level]bugtrack.Level{
		zerolog.TraceLevel: bugtrack.LevelDebug,
		zerolog.DebugLevel: bugtrack.LevelDebug,
		zerolog.InfoLevel:  bugtrack.LevelInfo,
		zerolog.WarnLevel:  bugtrack.LevelWarning,
		zerolog.ErrorLevel: bugtrack.LevelError,
		zerolog.FatalLevel: bugtrack.LevelFatal,
		zerolog.PanicLevel: bugtrack.LevelFatal,
	}

	// Ensure that the Writer implements the io.WriteCloser interface.
	_ = io.WriteCloser(new(Writer))

	now = time.Now
)

// These default log field keys are used to pass specific metadata in a way that
// BugTrack understands. If they are found in the log fields, and the value is of
// the expected datatype, it will be converted from a generic field, into BugTrack
// metadata.
const (
	// FieldUser holds a User or *User value.
	FieldUser = "user"
	// FieldFingerprint holds a string slice ([]string), used to dictate the
	// grouping of this event.
	FieldFingerprint = "fingerprint"

	// These fields are simply omitted, as they are duplicated by the BugTrack SDK.
	FieldGoVersion = "go_version"
	FieldMaxProcs  = "go_maxprocs"

	// Name of the logger used by the BugTrack SDK.
	logger = "zerolog"
)

type Options struct {
	// Levels specifies the log levels that will trigger event sending to BugTrack.
	// Only log messages at these levels will be sent. By default, the levels are
	// Error, Fatal, and Panic.
	Levels []zerolog.Level

	// WithBreadcrumbs, when enabled, adds log entries as breadcrumbs in BugTrack.
	// Breadcrumbs provide a trail of events leading up to an error, which can
	// be invaluable for understanding the context of issues.
	WithBreadcrumbs bool

	// FlushTimeout sets the maximum duration allowed for flushing events to BugTrack.
	// This is the time limit within which all pending events must be sent to BugTrack
	// before the application exits. A typical use is ensuring all logs are sent before
	// application shutdown. The default timeout is usually 3 seconds.
	FlushTimeout time.Duration
}

func (o *Options) SetDefaults() {
	if len(o.Levels) == 0 {
		o.Levels = []zerolog.Level{
			zerolog.ErrorLevel,
			zerolog.FatalLevel,
			zerolog.PanicLevel,
		}
	}

	if o.FlushTimeout == 0 {
		o.FlushTimeout = 3 * time.Second
	}
}

// New creates a writer using a BugTrack scope context and options.
func New(ctx context.Context, opts Options) (*Writer, error) {
	if ctx == nil {
		return nil, errors.New("context cannot be nil")
	}
	if bugtrack.ScopeFromContext(ctx) == nil {
		ctx, _ = bugtrack.WithScope(ctx)
	}

	opts.SetDefaults()

	levels := make(map[zerolog.Level]struct{}, len(opts.Levels))
	for _, lvl := range opts.Levels {
		levels[lvl] = struct{}{}
	}

	return &Writer{
		ctx:             ctx,
		levels:          levels,
		flushTimeout:    opts.FlushTimeout,
		withBreadcrumbs: opts.WithBreadcrumbs,
	}, nil
}

// Writer is a bugtrack events writer with std io.Writer interface.
type Writer struct {
	ctx             context.Context
	levels          map[zerolog.Level]struct{}
	flushTimeout    time.Duration
	withBreadcrumbs bool
}

// addBreadcrumb adds event as a breadcrumb.
func (w *Writer) addBreadcrumb(event *bugtrack.Event) {
	if !w.withBreadcrumbs {
		return
	}

	breadcrumbType := "default"
	switch event.Level {
	case bugtrack.LevelFatal, bugtrack.LevelError:
		breadcrumbType = "error"
	}

	category := event.Tags["category"]

	data := make(map[string]any, len(event.Tags))
	for k, v := range event.Tags {
		data[k] = v
	}

	bugtrack.AddBreadcrumb(w.ctx, &bugtrack.Breadcrumb{
		Type:     breadcrumbType,
		Category: category,
		Message:  event.Message,
		Level:    event.Level,
		Data:     data,
	})
}

// Write handles zerolog's json and sends events to bugtrack.
func (w *Writer) Write(data []byte) (int, error) {
	n := len(data)

	lvl, err := parseLogLevel(data)
	if err != nil {
		return n, nil
	}

	event, ok := parseLogEvent(data)
	if !ok {
		return n, nil
	}

	event.Level, ok = levelsMapping[lvl]
	if !ok {
		return n, nil
	}

	if _, enabled := w.levels[lvl]; !enabled {
		// if the level is not enabled, add event as a breadcrumb
		w.addBreadcrumb(event)
		return n, nil
	}

	bugtrack.CaptureEvent(w.ctx, event)
	// should flush before os.Exit
	if event.Level == bugtrack.LevelFatal {
		util.FlushWithTimeout(bugtrack.ClientFromContext(w.ctx), w.flushTimeout)
	}

	return n, nil
}

func (w *Writer) WriteLevel(level zerolog.Level, p []byte) (int, error) {
	n := len(p)

	event, ok := parseLogEvent(p)
	if !ok {
		return n, nil
	}

	event.Level, ok = levelsMapping[level]
	if !ok {
		return n, nil
	}

	if _, enabled := w.levels[level]; !enabled {
		// if the level is not enabled, add event as a breadcrumb
		w.addBreadcrumb(event)
		return n, nil
	}

	bugtrack.CaptureEvent(w.ctx, event)
	// should flush before os.Exit
	if event.Level == bugtrack.LevelFatal {
		util.FlushWithTimeout(bugtrack.ClientFromContext(w.ctx), w.flushTimeout)
	}

	return n, nil
}

// Close forces client to flush all pending events.
// Can be useful before application exits.
func (w *Writer) Close() error {
	if ok := util.FlushWithTimeout(bugtrack.ClientFromContext(w.ctx), w.flushTimeout); !ok {
		return ErrFlushTimeout
	}
	return nil
}

func parseLogLevel(data []byte) (zerolog.Level, error) {
	level, err := jsonparser.GetUnsafeString(data, zerolog.LevelFieldName)
	if err != nil {
		return zerolog.Disabled, nil
	}

	return zerolog.ParseLevel(level)
}

func parseLogEvent(data []byte) (*bugtrack.Event, bool) {
	event := bugtrack.NewEvent()
	event.Timestamp = now()
	event.Logger = logger

	err := jsonparser.ObjectEach(data, func(key, value []byte, dataType jsonparser.ValueType, _ int) error {
		k := string(key)
		switch k {
		case zerolog.MessageFieldName:
			event.Message = stringValue(value, dataType)
		case zerolog.ErrorFieldName:
			event.Exception = append(event.Exception, bugtrack.Exception{
				Value:      stringValue(value, dataType),
				Stacktrace: bugtrack.NewStacktrace(),
			})
		case zerolog.LevelFieldName, zerolog.TimestampFieldName:
		case FieldUser:
			var user bugtrack.User
			err := json.Unmarshal(value, &user)
			if err != nil {
				event.Tags[k] = string(value)
			} else {
				event.User = user
			}
		case FieldFingerprint:
			var fp []string
			err := json.Unmarshal(value, &fp)
			if err != nil {
				event.Tags[k] = string(value)
			} else {
				event.Fingerprint = fp
			}
		case FieldGoVersion, FieldMaxProcs:
		default:
			event.Tags[k] = stringValue(value, dataType)
		}
		return nil
	})
	return event, err == nil
}

// stringValue returns the unescaped contents of a JSON string value.
// jsonparser.ObjectEach hands over string values still escaped, so without
// this quotes, backslashes and newlines reach BugTrack as \", \\ and \n.
func stringValue(value []byte, dataType jsonparser.ValueType) string {
	if dataType == jsonparser.String {
		if s, err := jsonparser.ParseString(value); err == nil {
			return s
		}
	}
	return string(value)
}
