<p align="center">
  <a href="https://bugtrack.local" target="_blank" align="center">
    <picture>
      <source srcset="https://bugtrack-brand.storage.googleapis.com/bugtrack-logo-white.png" media="(prefers-color-scheme: dark)" />
      <img src="https://bugtrack-brand.storage.googleapis.com/bugtrack-wordmark-dark-280x84.png" alt="BugTrack" width="280">
    </picture>
  </a>
  <br />
</p>

# Official BugTrack Integration for slog

**Go.dev Documentation:** https://pkg.go.dev/github.com/cipl-sheik/bugtracking-go/slog
**Example Usage:** https://github.com/cipl-sheik/bugtracking-go/tree/master/_examples/slog

---

## Installation

```sh
go get github.com/cipl-sheik/bugtracking-go/slog

```

## Usage

```go
package main

import (
	"context"
	"log/slog"

	"github.com/cipl-sheik/bugtracking-go"
	bugtrackslog "github.com/cipl-sheik/bugtracking-go/slog"
)

func main() {
	// Initialize BugTrack
	err := bugtrack.Init(bugtrack.ClientOptions{
		Dsn: "your-public-dsn",
		Debug: true,
	})
	if err != nil {
		panic(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5 * time.Second)
		defer cancel()
		bugtrack.Flush(ctx)
	}()

	ctx := context.Background()
	handler := bugtrackslog.Option{
		LogLevel: []slog.Level{slog.LevelWarn, slog.LevelInfo, slog.LevelError, bugtrackslog.LevelFatal},
	}.NewBugTrackHandler(ctx)
	logger := slog.New(handler)

	// Example logging
	logger.Info("This will be sent to BugTrack as a log")
	logger.Error("An error occurred", "user", "test-user")
	// These will be ignored
	logger.Debug("This will be ignored")
}
```

## Configuration

The slog-bugtrack package offers several options to customize how logs are handled and sent to BugTrack. These are specified through the Option struct:

- `LogLevel`: Slice of specific levels to send `Log` entries to BugTrack. Defaults to `[]slog.Level{slog.LevelDebug, slog.LevelInfo, slog.LevelWarn, slog.LevelError, LevelFatal}`.

- `AttrFromContext`: Functions to extract additional attributes from the context.

- `AddSource`: Include file/line source info in BugTrack log attributes. Defaults to `false`.

- `ReplaceAttr`:  Allows modification or filtering of attributes before sending to BugTrack.


### Example Customization

```go
handler := slogBugTrack.Option{
	LogLevel: []slog.Level{slog.LevelWarn, slog.LevelError, bugtrackslog.LevelFatal},
	AddSource: true,
}.NewBugTrackHandler(ctx)
```
## Notes

- Always call `Flush` or `FlushWithContext` to ensure all logs are sent to BugTrack before program termination
