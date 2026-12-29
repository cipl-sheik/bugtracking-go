# BugTrack Zap Integration

This package provides a [zap](https://github.com/uber-go/zap) `Core` implementation that sends logs to BugTrack.

## Installation

```bash
go get github.com/cipl-sheik/bugtracking-go/zap
```

## Usage

```go
package main

import (
    "context"
    "errors"
    "time"

    "github.com/cipl-sheik/bugtracking-go"
    bugtrackzap "github.com/cipl-sheik/bugtracking-go/zap"
    "go.uber.org/zap"
    "go.uber.org/zap/zapcore"
)

func main() {
    // Initialize BugTrack with logs enabled
    err := bugtrack.Init(bugtrack.ClientOptions{
        Dsn:        "your-bugtrack-dsn",
    })
    if err != nil {
        panic(err)
    }
    defer func() {
        ctx, cancel := context.WithTimeout(context.Background(), 2 * time.Second)
        defer cancel()
        bugtrack.Flush(ctx)
    }()

    // Create the BugTrack core
    ctx := context.Background()
    bugtrackCore := bugtrackzap.NewBugTrackCore(ctx, bugtrackzap.Option{
        Level: []zapcore.Level{
            zapcore.InfoLevel,
            zapcore.WarnLevel,
            zapcore.ErrorLevel,
        },
        AddCaller: true,
    })

    // Create a zap logger with the BugTrack core
    logger := zap.New(bugtrackCore)

    // Log messages will be sent to BugTrack
    logger.Info("Application started",
        zap.String("version", "1.0.0"),
        zap.String("environment", "production"),
    )

    logger.Warn("High memory usage",
        zap.Float64("usage_percent", 85.5),
    )

    logger.Error("Database connection failed",
        zap.Error(errors.New("connection timeout")),
        zap.String("host", "db.example.com"),
    )
}
```

## Using with Multiple Cores (Tee)

A common pattern is to log to both the console and BugTrack. Use `zapcore.NewTee` to combine multiple cores:

```go
package main

import (
    "context"
    "os"
    "time"

    "github.com/cipl-sheik/bugtracking-go"
    bugtrackzap "github.com/cipl-sheik/bugtracking-go/zap"
    "go.uber.org/zap"
    "go.uber.org/zap/zapcore"
)

func main() {
    // Initialize BugTrack
    bugtrack.Init(bugtrack.ClientOptions{
        Dsn:        "your-bugtrack-dsn",
    })
    defer func() {
        ctx, cancel := context.WithTimeout(context.Background(), 2 * time.Second)
        defer cancel()
        bugtrack.Flush(ctx)
    }()

    // Create encoder config
    encoderConfig := zap.NewProductionEncoderConfig()
    encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

    // Console core - logs everything to stdout
    consoleEncoder := zapcore.NewConsoleEncoder(encoderConfig)
    consoleCore := zapcore.NewCore(
        consoleEncoder,
        zapcore.AddSync(os.Stdout),
        zapcore.DebugLevel,
    )

    // BugTrack core - only sends Warn and above to BugTrack
    ctx := context.Background()
    bugtrackCore := bugtrackzap.NewBugTrackCore(ctx, bugtrackzap.Option{
        Level: []zapcore.Level{
            zapcore.WarnLevel,
            zapcore.ErrorLevel,
        },
    })

    // Combine cores
    combinedCore := zapcore.NewTee(consoleCore, bugtrackCore)

    // Create logger with caller info
    logger := zap.New(combinedCore, zap.AddCaller())

    // Debug goes to console only
    logger.Debug("Debug message - console only")

    // Warn goes to both console and BugTrack
    logger.Warn("Warning message - console and BugTrack")
}
```

## Configuration Options

### Option struct

| Field          | Type              | Description                                | Default                          |
| -------------- | ----------------- | ------------------------------------------ | -------------------------------- |
| `Level`        | `[]zapcore.Level` | Zap levels to capture and send to BugTrack   | All levels (Debug through Fatal) |
| `AddCaller`    | `bool`            | Include caller info (file, line, function) | `false`                          |
| `FlushTimeout` | `time.Duration`   | How long to wait when syncing/flushing     | 5 seconds                        |

## Context and Tracing

The BugTrack core respects the context passed during initialization. If you have BugTrack tracing enabled, logs will be associated with the current span.

### Option 1: Pass context when creating the core

```go
ctx := context.Background()

// Start a transaction
ctx, span := bugtrack.StartSpan(ctx, "operation.name")
defer span.Finish()

// Create logger with the span's context
bugtrackCore := bugtrackzap.NewBugTrackCore(ctx, bugtrackzap.Option{})
logger := zap.New(bugtrackCore)

// This log will be associated with the transaction
logger.Info("Processing started")
```

### Option 2: Use the Context() helper for dynamic trace propagation

If you need to propagate different contexts for different log calls, use the `Context()` helper with `logger.With()`:

```go
// Create logger with base context
bugtrackCore := bugtrackzap.NewBugTrackCore(context.Background(), bugtrackzap.Option{})
logger := zap.New(bugtrackCore)

// Start a transaction
ctx, span := bugtrack.StartSpan(ctx, "operation.name")
defer span.Finish()

// Create a logger scoped to this transaction
scopedLogger := logger.With(bugtrackzap.Context(ctx))

// These logs will be associated with the transaction
scopedLogger.Info("Processing started")
scopedLogger.Info("Processing completed")

// Or pass the context to a single log call
logger.Info("Processing step", bugtrackzap.Context(ctx))
```

## Notes

- This integration only sends logs to BugTrack (not events/errors). For error reporting, use the main `bugtrack-go` package.
- Call `bugtrack.Flush()` before your application exits to ensure all logs are sent.
