package bugtrackzap

import (
	"context"
	"testing"
	"time"

	"github.com/cipl-sheik/bugtracking-go"
	"github.com/cipl-sheik/bugtracking-go/internal/bugtracktest"
	"github.com/cipl-sheik/bugtracking-go/internal/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func newMockTransport() (context.Context, *bugtracktest.Transport) {
	ctx := context.Background()
	mockTransport := &bugtracktest.Transport{}
	mockClient, _ := bugtrack.NewClient(bugtrack.ClientOptions{
		Dsn:       "https://public@example.com/1",
		Transport: mockTransport,
	})
	ctx, _ = bugtrack.WithScope(ctx)
	ctx = bugtrack.ContextWithClient(ctx, mockClient)
	return ctx, mockTransport
}

func TestBugTrackCore_Enabled(t *testing.T) {
	tests := map[string]struct {
		logLevels  []zapcore.Level
		checkLevel zapcore.Level
		expected   bool
	}{
		"Debug enabled": {
			logLevels:  []zapcore.Level{zapcore.DebugLevel, zapcore.InfoLevel},
			checkLevel: zapcore.DebugLevel,
			expected:   true,
		},
		"Debug not enabled": {
			logLevels:  []zapcore.Level{zapcore.InfoLevel, zapcore.WarnLevel},
			checkLevel: zapcore.DebugLevel,
			expected:   false,
		},
		"Error in all levels": {
			logLevels:  []zapcore.Level{zapcore.DebugLevel, zapcore.InfoLevel, zapcore.WarnLevel, zapcore.ErrorLevel},
			checkLevel: zapcore.ErrorLevel,
			expected:   true,
		},
		"Empty levels": {
			logLevels:  []zapcore.Level{},
			checkLevel: zapcore.InfoLevel,
			expected:   false,
		},
		"Only fatal": {
			logLevels:  []zapcore.Level{zapcore.FatalLevel},
			checkLevel: zapcore.FatalLevel,
			expected:   true,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			ctx, _ := newMockTransport()
			core := NewBugTrackCore(ctx, Option{Level: tt.logLevels})
			assert.Equal(t, tt.expected, core.Enabled(tt.checkLevel))
		})
	}
}

func TestBugTrackCore_DefaultOptions(t *testing.T) {
	ctx, _ := newMockTransport()
	core := NewBugTrackCore(ctx, Option{})

	assert.True(t, core.Enabled(zapcore.DebugLevel))
	assert.True(t, core.Enabled(zapcore.InfoLevel))
	assert.True(t, core.Enabled(zapcore.WarnLevel))
	assert.True(t, core.Enabled(zapcore.ErrorLevel))
	assert.True(t, core.Enabled(zapcore.DPanicLevel))
	assert.True(t, core.Enabled(zapcore.PanicLevel))
	assert.True(t, core.Enabled(zapcore.FatalLevel))

	assert.Equal(t, 5*time.Second, core.option.FlushTimeout)
}

func TestBugTrackCore_With(t *testing.T) {
	ctx, _ := newMockTransport()
	core := NewBugTrackCore(ctx, Option{})

	newCore := core.With([]zapcore.Field{
		zap.String("service", "test-service"),
		zap.Int("version", 1),
	})

	bugtrackCore := newCore.(*BugTrackCore)
	assert.Len(t, bugtrackCore.fields, 2)
	assert.Equal(t, "service", bugtrackCore.fields[0].Key)
	assert.Equal(t, "version", bugtrackCore.fields[1].Key)

	assert.Len(t, core.fields, 0)
}

func TestBugTrackCore_WithChained(t *testing.T) {
	ctx, _ := newMockTransport()
	core := NewBugTrackCore(ctx, Option{})

	newCore := core.
		With([]zapcore.Field{zap.String("field1", "value1")}).
		With([]zapcore.Field{zap.String("field2", "value2")}).
		With([]zapcore.Field{zap.String("field3", "value3")})

	bugtrackCore := newCore.(*BugTrackCore)
	assert.Len(t, bugtrackCore.fields, 3)
}

func TestBugTrackCore_Check(t *testing.T) {
	ctx, _ := newMockTransport()
	core := NewBugTrackCore(ctx, Option{
		Level: []zapcore.Level{zapcore.InfoLevel, zapcore.ErrorLevel},
	})

	entry := zapcore.Entry{
		Level:   zapcore.InfoLevel,
		Message: "test message",
	}

	ce := &zapcore.CheckedEntry{}
	result := core.Check(entry, ce)
	assert.NotNil(t, result)

	entry.Level = zapcore.DebugLevel
	ce = &zapcore.CheckedEntry{}
	result = core.Check(entry, ce)
	assert.Equal(t, ce, result)
}

func TestBugTrackCore_Write(t *testing.T) {
	ctx, mockTransport := newMockTransport()
	core := NewBugTrackCore(ctx, Option{
		Level: []zapcore.Level{zapcore.InfoLevel},
	})

	entry := zapcore.Entry{
		Level:   zapcore.InfoLevel,
		Message: "test log message",
		Time:    time.Now(),
	}

	fields := []zapcore.Field{
		zap.String("key", "value"),
		zap.Int("count", 42),
	}

	err := core.Write(entry, fields)
	assert.NoError(t, err)

	testutils.FlushWithTimeout(bugtrack.ClientFromContext(ctx), testutils.FlushTimeout())

	events := mockTransport.LogBatches()
	require.Equal(t, 1, len(events))
	require.NotEmpty(t, events[0].Logs)

	log := events[0].Logs[0]
	assert.Equal(t, "test log message", log.Body)
	assert.Equal(t, bugtrack.LogLevelInfo, log.Level)

	keyAttr, found := log.Attributes["key"]
	assert.True(t, found)
	assert.Equal(t, "value", keyAttr.AsInterface())

	countAttr, found := log.Attributes["count"]
	assert.True(t, found)
	assert.Equal(t, int64(42), countAttr.AsInterface())
}

func TestBugTrackCore_WriteWithAccumulatedFields(t *testing.T) {
	ctx, mockTransport := newMockTransport()
	core := NewBugTrackCore(ctx, Option{
		Level: []zapcore.Level{zapcore.InfoLevel},
	})

	coreWithFields := core.With([]zapcore.Field{
		zap.String("service", "my-service"),
	})

	entry := zapcore.Entry{
		Level:   zapcore.InfoLevel,
		Message: "test with accumulated fields",
		Time:    time.Now(),
	}

	additionalFields := []zapcore.Field{
		zap.String("request_id", "123"),
	}

	err := coreWithFields.Write(entry, additionalFields)
	assert.NoError(t, err)

	testutils.FlushWithTimeout(bugtrack.ClientFromContext(ctx), testutils.FlushTimeout())

	events := mockTransport.LogBatches()
	require.Equal(t, 1, len(events))
	require.NotEmpty(t, events[0].Logs)

	log := events[0].Logs[0]

	serviceAttr, found := log.Attributes["service"]
	assert.True(t, found)
	assert.Equal(t, "my-service", serviceAttr.AsInterface())

	reqIDAttr, found := log.Attributes["request_id"]
	assert.True(t, found)
	assert.Equal(t, "123", reqIDAttr.AsInterface())
}

func TestBugTrackCore_WriteWithCaller(t *testing.T) {
	ctx, mockTransport := newMockTransport()
	core := NewBugTrackCore(ctx, Option{
		Level:     []zapcore.Level{zapcore.InfoLevel},
		AddCaller: true,
	})

	entry := zapcore.Entry{
		Level:   zapcore.InfoLevel,
		Message: "test with caller",
		Time:    time.Now(),
		Caller: zapcore.EntryCaller{
			Defined:  true,
			File:     "/path/to/file.go",
			Line:     42,
			Function: "myFunction",
		},
	}

	err := core.Write(entry, nil)
	assert.NoError(t, err)

	testutils.FlushWithTimeout(bugtrack.ClientFromContext(ctx), testutils.FlushTimeout())

	events := mockTransport.LogBatches()
	require.Equal(t, 1, len(events))
	require.NotEmpty(t, events[0].Logs)

	log := events[0].Logs[0]

	fileAttr, found := log.Attributes["code.filepath"]
	assert.True(t, found)
	assert.Equal(t, "/path/to/file.go", fileAttr.AsInterface())

	lineAttr, found := log.Attributes["code.lineno"]
	assert.True(t, found)
	assert.Equal(t, int64(42), lineAttr.AsInterface())

	funcAttr, found := log.Attributes["code.function"]
	assert.True(t, found)
	assert.Equal(t, "myFunction", funcAttr.AsInterface())
}

func TestBugTrackCore_WriteWithLoggerName(t *testing.T) {
	ctx, mockTransport := newMockTransport()
	core := NewBugTrackCore(ctx, Option{
		Level: []zapcore.Level{zapcore.InfoLevel},
	})

	entry := zapcore.Entry{
		Level:      zapcore.InfoLevel,
		Message:    "test with logger name",
		LoggerName: "my.logger.name",
		Time:       time.Now(),
	}

	err := core.Write(entry, nil)
	assert.NoError(t, err)

	testutils.FlushWithTimeout(bugtrack.ClientFromContext(ctx), testutils.FlushTimeout())

	events := mockTransport.LogBatches()
	require.Equal(t, 1, len(events))
	require.NotEmpty(t, events[0].Logs)

	log := events[0].Logs[0]

	nameAttr, found := log.Attributes["logger.name"]
	assert.True(t, found)
	assert.Equal(t, "my.logger.name", nameAttr.AsInterface())
}

func TestBugTrackCore_WriteWithStack(t *testing.T) {
	ctx, mockTransport := newMockTransport()
	core := NewBugTrackCore(ctx, Option{
		Level: []zapcore.Level{zapcore.ErrorLevel},
	})

	entry := zapcore.Entry{
		Level:   zapcore.ErrorLevel,
		Message: "error with stack",
		Time:    time.Now(),
		Stack:   "goroutine 1 [running]:\nmain.main()\n\t/path/to/main.go:10",
	}

	err := core.Write(entry, nil)
	assert.NoError(t, err)

	testutils.FlushWithTimeout(bugtrack.ClientFromContext(ctx), testutils.FlushTimeout())

	events := mockTransport.LogBatches()
	require.Equal(t, 1, len(events))
	require.NotEmpty(t, events[0].Logs)

	log := events[0].Logs[0]

	stackAttr, found := log.Attributes["exception.stacktrace"]
	assert.True(t, found)
	assert.Contains(t, stackAttr.AsInterface(), "goroutine 1")
}

func TestBugTrackCore_LogLevels(t *testing.T) {
	tests := []struct {
		name          string
		zapLevel      zapcore.Level
		expectedLevel bugtrack.LogLevel
	}{
		{
			name:          "Debug level",
			zapLevel:      zapcore.DebugLevel,
			expectedLevel: bugtrack.LogLevelDebug,
		},
		{
			name:          "Info level",
			zapLevel:      zapcore.InfoLevel,
			expectedLevel: bugtrack.LogLevelInfo,
		},
		{
			name:          "Warn level",
			zapLevel:      zapcore.WarnLevel,
			expectedLevel: bugtrack.LogLevelWarn,
		},
		{
			name:          "Error level",
			zapLevel:      zapcore.ErrorLevel,
			expectedLevel: bugtrack.LogLevelError,
		},
		{
			name:          "DPanic level",
			zapLevel:      zapcore.DPanicLevel,
			expectedLevel: bugtrack.LogLevelError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, mockTransport := newMockTransport()
			core := NewBugTrackCore(ctx, Option{
				Level: []zapcore.Level{tt.zapLevel},
			})

			entry := zapcore.Entry{
				Level:   tt.zapLevel,
				Message: "test message",
				Time:    time.Now(),
			}

			err := core.Write(entry, nil)
			assert.NoError(t, err)

			testutils.FlushWithTimeout(bugtrack.ClientFromContext(ctx), testutils.FlushTimeout())

			events := mockTransport.LogBatches()
			require.Equal(t, 1, len(events))
			require.NotEmpty(t, events[0].Logs)

			assert.Equal(t, tt.expectedLevel, events[0].Logs[0].Level)
		})
	}
}

func TestBugTrackCore_Origin(t *testing.T) {
	ctx, mockTransport := newMockTransport()
	core := NewBugTrackCore(ctx, Option{
		Level: []zapcore.Level{zapcore.InfoLevel},
	})

	entry := zapcore.Entry{
		Level:   zapcore.InfoLevel,
		Message: "test origin",
		Time:    time.Now(),
	}

	err := core.Write(entry, nil)
	assert.NoError(t, err)

	testutils.FlushWithTimeout(bugtrack.ClientFromContext(ctx), testutils.FlushTimeout())

	events := mockTransport.LogBatches()
	require.Equal(t, 1, len(events))
	require.NotEmpty(t, events[0].Logs)

	originAttr, found := events[0].Logs[0].Attributes["bugtrack.origin"]
	assert.True(t, found)
	assert.Equal(t, ZapOrigin, originAttr.AsInterface())
}

func TestBugTrackCore_Integration(t *testing.T) {
	ctx, mockTransport := newMockTransport()
	bugtrackCore := NewBugTrackCore(ctx, Option{
		Level:     []zapcore.Level{zapcore.InfoLevel, zapcore.WarnLevel, zapcore.ErrorLevel},
		AddCaller: true,
	})

	logger := zap.New(bugtrackCore)
	logger.Info("user logged in", zap.String("user_id", "123"), zap.String("ip", "192.168.1.1"))
	logger.Warn("high memory usage", zap.Float64("usage_percent", 85.5))

	testutils.FlushWithTimeout(bugtrack.ClientFromContext(ctx), testutils.FlushTimeout())

	events := mockTransport.LogBatches()
	require.Equal(t, 1, len(events))
	require.Equal(t, 2, len(events[0].Logs))

	log1 := events[0].Logs[0]
	assert.Equal(t, "user logged in", log1.Body)
	assert.Equal(t, bugtrack.LogLevelInfo, log1.Level)

	userIDAttr, found := log1.Attributes["user_id"]
	assert.True(t, found)
	assert.Equal(t, "123", userIDAttr.AsInterface())

	// Check second log
	log2 := events[0].Logs[1]
	assert.Equal(t, "high memory usage", log2.Body)
	assert.Equal(t, bugtrack.LogLevelWarn, log2.Level)

	usageAttr, found := log2.Attributes["usage_percent"]
	assert.True(t, found)
	assert.Equal(t, 85.5, usageAttr.AsInterface())
}

func TestBugTrackCore_IntegrationWithTee(t *testing.T) {
	ctx, mockTransport := newMockTransport()
	bugtrackCore := NewBugTrackCore(ctx, Option{
		Level: []zapcore.Level{zapcore.WarnLevel, zapcore.ErrorLevel},
	})

	// Create a tee with both a noop core and bugtrack core
	// This simulates the common pattern of logging to console AND bugtrack
	combinedCore := zapcore.NewTee(
		zapcore.NewNopCore(),
		bugtrackCore,
	)

	logger := zap.New(combinedCore)
	logger.Debug("debug message")
	logger.Info("info message")
	logger.Warn("warning message")
	logger.Error("error message")

	testutils.FlushWithTimeout(bugtrack.ClientFromContext(ctx), testutils.FlushTimeout())

	events := mockTransport.LogBatches()
	require.Equal(t, 1, len(events))
	require.Equal(t, 2, len(events[0].Logs))

	assert.Equal(t, "warning message", events[0].Logs[0].Body)
	assert.Equal(t, "error message", events[0].Logs[1].Body)
}

func TestBugTrackCore_IntegrationWithSugaredLogger(t *testing.T) {
	ctx, mockTransport := newMockTransport()
	bugtrackCore := NewBugTrackCore(ctx, Option{
		Level: []zapcore.Level{zapcore.InfoLevel},
	})

	logger := zap.New(bugtrackCore).Sugar()
	logger.Infow("request processed",
		"method", "GET",
		"path", "/api/users",
		"status", 200,
	)

	testutils.FlushWithTimeout(bugtrack.ClientFromContext(ctx), testutils.FlushTimeout())

	events := mockTransport.LogBatches()
	require.Equal(t, 1, len(events))
	require.NotEmpty(t, events[0].Logs)

	log := events[0].Logs[0]
	assert.Equal(t, "request processed", log.Body)

	methodAttr, found := log.Attributes["method"]
	assert.True(t, found)
	assert.Equal(t, "GET", methodAttr.AsInterface())

	statusAttr, found := log.Attributes["status"]
	assert.True(t, found)
	assert.Equal(t, int64(200), statusAttr.AsInterface())
}

func TestBugTrackCore_ContextField(t *testing.T) {
	ctx, _ := newMockTransport()

	spanCtx, span := bugtrack.StartSpan(ctx, "test.operation")
	newCtx := spanCtx
	defer span.Finish()

	core := NewBugTrackCore(ctx, Option{
		Level: []zapcore.Level{zapcore.InfoLevel},
	})
	coreWithCtx := core.With([]zapcore.Field{
		Context(newCtx),
	})
	bugtrackCore := coreWithCtx.(*BugTrackCore)

	assert.Equal(t, newCtx, bugtrackCore.ctx)
	assert.Len(t, bugtrackCore.fields, 0)
}

func TestBugTrackCore_ContextFieldWithOtherFields(t *testing.T) {
	ctx, _ := newMockTransport()
	spanCtx, span := bugtrack.StartSpan(ctx, "test.operation")
	newCtx := spanCtx
	defer span.Finish()

	core := NewBugTrackCore(ctx, Option{
		Level: []zapcore.Level{zapcore.InfoLevel},
	})

	coreWithCtx := core.With([]zapcore.Field{
		zap.String("service", "test-service"),
		Context(newCtx),
		zap.Int("version", 1),
	})
	bugtrackCore := coreWithCtx.(*BugTrackCore)

	assert.Equal(t, newCtx, bugtrackCore.ctx)
	assert.Len(t, bugtrackCore.fields, 2)
	assert.Equal(t, "service", bugtrackCore.fields[0].Key)
	assert.Equal(t, "version", bugtrackCore.fields[1].Key)
}

func TestBugTrackCore_ContextFieldPerCall(t *testing.T) {
	ctx, mockTransport := newMockTransport()

	requestCtx, _ := bugtrack.WithScope(ctx)
	spanCtx, span := bugtrack.StartSpan(requestCtx, "test-transaction")
	defer span.Finish()

	logger := zap.New(NewBugTrackCore(ctx, Option{
		Level:        []zapcore.Level{zapcore.InfoLevel},
		FlushTimeout: testutils.FlushTimeout(),
	}))
	logger.Info("linked", Context(spanCtx), zap.String("key", "value"))
	logger.Info("not linked")
	require.NoError(t, logger.Sync())

	var logs []bugtrack.Log
	for _, event := range mockTransport.LogBatches() {
		logs = append(logs, event.Logs...)
	}
	require.Len(t, logs, 2)

	assert.Equal(t, "linked", logs[0].Body)
	assert.Equal(t, span.TraceID, logs[0].TraceID)
	assert.Equal(t, span.SpanID, logs[0].SpanID)
	assert.Equal(t, "value", logs[0].Attributes["key"].AsInterface())
	assert.NotContains(t, logs[0].Attributes, "_bugtrack_context")

	assert.Equal(t, "not linked", logs[1].Body)
	assert.NotEqual(t, span.TraceID, logs[1].TraceID)
}

func TestBugTrackCore_ContextFieldInLogger(t *testing.T) {
	ctx, mockTransport := newMockTransport()

	spanCtx, span := bugtrack.StartSpan(ctx, "test-transaction")
	txnCtx := spanCtx
	defer span.Finish()

	logger := zap.New(NewBugTrackCore(context.Background(), Option{
		Level: []zapcore.Level{zapcore.InfoLevel},
	}))
	logger = logger.With(Context(txnCtx))
	logger.Info("test message with trace context", zap.String("key", "value"))
	require.NoError(t, logger.Sync())

	events := mockTransport.LogBatches()
	require.Equal(t, 1, len(events))
	require.NotEmpty(t, events[0].Logs)

	log := events[0].Logs[0]
	assert.Equal(t, "test message with trace context", log.Body)

	keyAttr, found := log.Attributes["key"]
	assert.True(t, found)
	assert.Equal(t, "value", keyAttr.AsInterface())
	assert.Equal(t, span.TraceID, events[0].Logs[0].TraceID)
	assert.Equal(t, span.SpanID, events[0].Logs[0].SpanID)
	require.NoError(t, zap.New(NewBugTrackCore(ctx, Option{FlushTimeout: testutils.FlushTimeout()})).Sync())

	scopeOnly := bugtrack.ContextWithScope(context.Background(), bugtrack.NewScope())
	scopeLogger := zap.New(NewBugTrackCore(ctx, Option{Level: []zapcore.Level{zapcore.InfoLevel}, FlushTimeout: testutils.FlushTimeout()})).With(Context(scopeOnly))
	scopeLogger.Info("scope only")
	require.NoError(t, scopeLogger.Sync())
	require.Len(t, mockTransport.LogBatches(), 2)

	noop := bugtrack.ContextWithClient(context.Background(), bugtrack.NewNoopClient())
	noopLogger := zap.New(NewBugTrackCore(ctx, Option{Level: []zapcore.Level{zapcore.InfoLevel}, FlushTimeout: testutils.FlushTimeout()})).With(Context(noop))
	noopLogger.Info("suppressed")
	require.Error(t, noopLogger.Sync())
	testutils.FlushWithTimeout(bugtrack.ClientFromContext(ctx), testutils.FlushTimeout())
	require.Len(t, mockTransport.LogBatches(), 2)
}
