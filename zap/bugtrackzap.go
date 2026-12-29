// Package bugtrackzap provides a zap Core implementation for sending logs to BugTrack.
package bugtrackzap

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/cipl-sheik/bugtracking-go"
	"github.com/cipl-sheik/bugtracking-go/attribute"
	"github.com/cipl-sheik/bugtracking-go/internal/contextkey"
	"github.com/cipl-sheik/bugtracking-go/internal/util"
	"go.uber.org/zap/zapcore"
)

const (
	// ZapOrigin is the BugTrack origin attribute value for zap logs.
	ZapOrigin = "auto.log.zap"

	// contextFieldKey is the key of the field created by Context.
	contextFieldKey = "_bugtrack_context"
)

// Ensure BugTrackCore implements zapcore.Core.
var _ zapcore.Core = (*BugTrackCore)(nil)

// Option configures the BugTrack zap Core.
type Option struct {
	// Level specifies the zap levels to capture and send to BugTrack as log entries.
	// Only logs at these specific levels will be processed.
	// Defaults to all levels: Debug, Info, Warn, Error, DPanic, Panic, Fatal.
	Level []zapcore.Level

	// AddCaller includes caller information (file, line, function) in logs.
	// Defaults to false.
	AddCaller bool

	// FlushTimeout specifies how long to wait when syncing/flushing logs.
	// Defaults to 5 seconds.
	FlushTimeout time.Duration
}

// BugTrackCore is a zapcore.Core implementation that sends logs to BugTrack.
type BugTrackCore struct {
	option Option
	logger bugtrack.Logger
	fields []zapcore.Field
	ctx    context.Context
}

// NewBugTrackCore creates a new zapcore.Core that sends logs to BugTrack.
func NewBugTrackCore(ctx context.Context, opts Option) *BugTrackCore {
	if opts.Level == nil {
		opts.Level = []zapcore.Level{
			zapcore.DebugLevel,
			zapcore.InfoLevel,
			zapcore.WarnLevel,
			zapcore.ErrorLevel,
			zapcore.DPanicLevel,
			zapcore.PanicLevel,
			zapcore.FatalLevel,
		}
	}
	if opts.FlushTimeout == 0 {
		opts.FlushTimeout = 5 * time.Second
	}

	logger := bugtrack.NewLogger(ctx)
	logger.SetAttributes(attribute.String("bugtrack.origin", ZapOrigin))

	return &BugTrackCore{
		option: opts,
		logger: logger,
		fields: []zapcore.Field{},
		ctx:    ctx,
	}
}

// Context returns a zapcore.Field that can be used with logger.With() to link
// traces with the provided context. This allows propagating BugTrack trace information
// from the context to logs. It can also be passed to a single log call.
//
// Example:
//
//	logger := zap.New(bugtrackzap.NewBugTrackCore(ctx, bugtrackzap.Option{}))
//	logger = logger.With(bugtrackzap.Context(requestCtx))
//	logger.Info("handling request") // This log will be linked to the trace in requestCtx
func Context(ctx context.Context) zapcore.Field {
	return zapcore.Field{
		Key:       contextFieldKey,
		Type:      zapcore.SkipType,
		Interface: ctx,
	}
}

// Enabled returns true if the given level is in the configured Level list.
func (c *BugTrackCore) Enabled(level zapcore.Level) bool {
	return slices.Contains(c.option.Level, level)
}

// With returns a new Core with the given fields added to the context.
func (c *BugTrackCore) With(fields []zapcore.Field) zapcore.Core {
	newCtx := c.ctx
	var filteredFields []zapcore.Field

	for _, field := range fields {
		if field.Key == contextFieldKey && field.Type == zapcore.SkipType {
			if ctx, ok := field.Interface.(context.Context); ok {
				newCtx = ctx
				continue
			}
		}
		filteredFields = append(filteredFields, field)
	}

	newFields := make([]zapcore.Field, len(c.fields), len(c.fields)+len(filteredFields))
	copy(newFields, c.fields)
	newFields = append(newFields, filteredFields...)

	return &BugTrackCore{
		option: c.option,
		logger: c.logger,
		fields: newFields,
		ctx:    newCtx,
	}
}

// Check determines whether the supplied Entry should be logged.
func (c *BugTrackCore) Check(entry zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if c.Enabled(entry.Level) {
		return ce.AddCore(entry, c)
	}
	return ce
}

// Write serializes the Entry and any Fields and sends them to BugTrack.
func (c *BugTrackCore) Write(entry zapcore.Entry, fields []zapcore.Field) error {
	ctx := c.ctx
	for _, field := range fields {
		if field.Key == contextFieldKey && field.Type == zapcore.SkipType {
			if fieldCtx, ok := field.Interface.(context.Context); ok {
				ctx = fieldCtx
			}
		}
	}

	logEntry := c.getLogEntry(ctx, entry.Level)
	if logEntry == nil {
		return nil
	}

	if c.option.AddCaller && entry.Caller.Defined {
		logEntry = logEntry.String("code.filepath", entry.Caller.File)
		logEntry = logEntry.Int("code.lineno", entry.Caller.Line)
		if entry.Caller.Function != "" {
			logEntry = logEntry.String("code.function", entry.Caller.Function)
		}
	}
	if entry.LoggerName != "" {
		logEntry = logEntry.String("logger.name", entry.LoggerName)
	}
	if entry.Stack != "" {
		logEntry = logEntry.String("exception.stacktrace", entry.Stack)
	}

	// Convert and add accumulated fields from With()
	for _, field := range c.fields {
		logEntry = zapFieldToLogEntry(logEntry, field)
	}
	// Convert and add fields from this specific log call
	for _, field := range fields {
		logEntry = zapFieldToLogEntry(logEntry, field)
	}
	logEntry.Emit(entry.Message)
	return nil
}

// Sync flushes any buffered log entries to BugTrack.
func (c *BugTrackCore) Sync() error {
	client := bugtrack.ClientFromContext(c.logger.GetCtx())
	if c.ctx != nil {
		if explicit, ok := c.ctx.Value(contextkey.Client{}).(*bugtrack.Client); ok {
			client = explicit
		}
	}
	if ok := util.FlushWithTimeout(client, c.option.FlushTimeout); !ok {
		return fmt.Errorf("failed to flush client: %v", client)
	}
	return nil
}

// getLogEntry returns the appropriate bugtrack.LogEntry for the given zap level.
func (c *BugTrackCore) getLogEntry(ctx context.Context, level zapcore.Level) bugtrack.LogEntry {
	var logEntry bugtrack.LogEntry

	switch level {
	case zapcore.DebugLevel:
		logEntry = c.logger.Debug()
	case zapcore.InfoLevel:
		logEntry = c.logger.Info()
	case zapcore.WarnLevel:
		logEntry = c.logger.Warn()
	case zapcore.ErrorLevel:
		logEntry = c.logger.Error()
	case zapcore.DPanicLevel:
		// DPanic is treated as Error in production
		logEntry = c.logger.Error()
	case zapcore.PanicLevel:
		logEntry = c.logger.Fatal()
	case zapcore.FatalLevel:
		logEntry = c.logger.Fatal()
	default:
		// For any other level, use Info
		logEntry = c.logger.Info()
	}

	return logEntry.WithCtx(ctx)
}
