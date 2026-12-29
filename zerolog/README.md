<p align="center">
  <a href="https://bugtrack.local" target="_blank" align="center">
    <picture>
      <source srcset="https://bugtrack-brand.storage.googleapis.com/bugtrack-logo-white.png" media="(prefers-color-scheme: dark)" />
      <img src="https://bugtrack-brand.storage.googleapis.com/bugtrack-wordmark-dark-280x84.png" alt="BugTrack" width="280">
    </picture>
  </a>
  <br />
</p>

# Official BugTrack Zerolog Writer for BugTrack-Go SDK

**Go.dev Documentation:** https://pkg.go.dev/github.com/bugtrack/bugtrackzerolog  
**Example Usage:** https://github.com/cipl-sheik/bugtracking-go/tree/master/_examples/zerolog

## Overview

This package provides a writer for the [Zerolog](https://github.com/rs/zerolog) logger, enabling seamless integration with [BugTrack](https://bugtrack.local). With this writer, logs at specific levels can be captured as BugTrack events, while others can be added as breadcrumbs for enhanced context.

## Installation

```sh
go get github.com/cipl-sheik/bugtracking-go/zerolog
```

## Usage

```go
package main

import (
	"context"
	"time"

	"github.com/rs/zerolog"
	"github.com/cipl-sheik/bugtracking-go"
	bugtrackzerolog "github.com/cipl-sheik/bugtracking-go/zerolog"
)

func main() {
	// Initialize BugTrack
	err := bugtrack.Init(bugtrack.ClientOptions{
		Dsn: "your-public-dsn",
	})
	if err != nil {
		panic(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2 * time.Second)
		defer cancel()
		bugtrack.Flush(ctx)
	}()

	// Configure BugTrack Zerolog Writer
	writer, err := bugtrackzerolog.New(context.Background(), bugtrackzerolog.Options{
		Levels:          []zerolog.Level{zerolog.ErrorLevel, zerolog.FatalLevel},
		FlushTimeout:    3 * time.Second,
		WithBreadcrumbs: true,
	})
	if err != nil {
		panic(err)
	}
	defer writer.Close()

	// Initialize Zerolog
	logger := zerolog.New(writer).With().Timestamp().Logger()

	// Example Logs
	logger.Info().Msg("This is an info message")           // Breadcrumb
	logger.Error().Msg("This is an error message")         // Captured as an event
	logger.Fatal().Msg("This is a fatal message")          // Captured as an event and flushes
}
```

## Configuration

The `bugtrackzerolog.New` function accepts a `context.Context` and a `bugtrackzerolog.Options` struct.

The writer sends events with the client configured by `bugtrack.Init`. To send them with a dedicated client instead, bind it to the context with `bugtrack.ContextWithClient(ctx, client)`.

If the context does not carry a scope, the writer uses its own scope, so breadcrumbs and events never touch the global scope.

The `bugtrackzerolog.Options` struct allows you to configure the following:

- `Levels`: An array of `zerolog.Level` that defines which log levels should be sent to BugTrack.
- `FlushTimeout`: A `time.Duration` that defines how long to wait before flushing events.
- `WithBreadcrumbs`: A `bool` that enables or disables adding logs as breadcrumbs for contextual logging. Non-event logs will appear as breadcrumbs in BugTrack.

## Notes

- Always call `Flush` to ensure all events are sent to BugTrack before program termination