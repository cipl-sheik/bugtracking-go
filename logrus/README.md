<p align="center">
  <a href="https://bugtrack.local" target="_blank" align="center">
    <picture>
      <source srcset="https://bugtrack-brand.storage.googleapis.com/bugtrack-logo-white.png" media="(prefers-color-scheme: dark)" />
      <img src="https://bugtrack-brand.storage.googleapis.com/bugtrack-wordmark-dark-280x84.png" alt="BugTrack" width="280">
    </picture>
  </a>
  <br />
</p>

# Official BugTrack Logrus Hook for BugTrack-go SDK

**Go.dev Documentation:** https://pkg.go.dev/github.com/cipl-sheik/bugtracking-go/logrus  
**Example Usage:** https://github.com/cipl-sheik/bugtracking-go/tree/master/_examples/logrus

## Installation

```sh
go get github.com/cipl-sheik/bugtracking-go/logrus
```

## Usage

```go
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/cipl-sheik/bugtracking-go"
	bugtracklogrus "github.com/cipl-sheik/bugtracking-go/logrus"
	"github.com/sirupsen/logrus"
)

func main() {
	// Initialize Logrus
	logger := logrus.New()

	// Log DEBUG and higher level logs to STDERR
	logger.Level = logrus.DebugLevel
	logger.Out = os.Stderr

	// Initialize BugTrack
	err := bugtrack.Init(bugtrack.ClientOptions{
		Dsn: "your-public-dsn",
		BeforeSendLog: func(log *bugtrack.Log) *bugtrack.Log {
			fmt.Println(log)
			return log
		},
	})
	if err != nil {
		panic(err)
	}

	// send logs on InfoLevel and above, using the client configured by bugtrack.Init
	logHook := bugtracklogrus.NewLogHook(context.Background(), []logrus.Level{
		logrus.InfoLevel,
		logrus.ErrorLevel,
		logrus.FatalLevel,
		logrus.PanicLevel,
	})
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5 * time.Second)
		defer cancel()
		logHook.Flush(ctx)
	}()
	logger.AddHook(logHook)

	// Flushes before calling os.Exit(1) when using logger.Fatal
	// (else all defers are not called, and BugTrack does not have time to send the log)
	logrus.RegisterExitHandler(func() {
		flushCtx, cancel := context.WithTimeout(context.Background(), 5 * time.Second)
		logHook.Flush(flushCtx)
		cancel()
	})

    // Log a InfoLevel entry STDERR which is sent as a log to BugTrack
    logger.Infof("Application has started")

	// Log an error to STDERR which is also sent to BugTrack as a log
	logger.Errorf("oh no!")

	// Log a fatal error to STDERR, which sends a log to BugTrack and terminates the application
	logger.Fatalf("can't continue...")
	
    // Example of logging with attributes
	logger.WithField("user", "test-user").Error("An error occurred")
}
```

## Configuration

The `bugtracklogrus` package accepts a context and an array of `logrus.Level`.
The `logrus.Level` array defines which log levels should be sent to BugTrack.

In addition, the Hook returned by `bugtracklogrus.NewLogHook` can be configured with the following options:

To send logs with a dedicated client, bind it to the context passed to `NewLogHook`:

```go
client, err := bugtrack.NewClient(bugtrack.ClientOptions{Dsn: "your-public-dsn"})
if err != nil {
    panic(err)
}
logHook := bugtracklogrus.NewLogHook(
    bugtrack.ContextWithClient(context.Background(), client),
    []logrus.Level{logrus.ErrorLevel},
)
```



- Setting default tags for all events sent to BugTrack

```go
bugtrackHook.AddTags(map[string]string{
    "key": "value",
})
```

- Using a per-entry context for scoped BugTrack clients, scopes, or traces

The hook reads the context attached to each log entry. Pass the operation's context with `WithContext` when logs should use an operation-specific client, scope, or trace:

```go
logger.WithContext(ctx).Info("handled request")
```


## Notes

- Always call `Flush` to ensure all logs are sent to BugTrack before program termination
