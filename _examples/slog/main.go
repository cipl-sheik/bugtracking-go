package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"log/slog"

	"github.com/cipl-sheik/bugtracking-go"
	bugtrackslog "github.com/cipl-sheik/bugtracking-go/slog"
)

func main() {
	err := bugtrack.Init(bugtrack.ClientOptions{
		Dsn: "",
	})
	if err != nil {
		log.Fatal(err)
	}

	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		bugtrack.Flush(ctx)
	}()

	ctx := context.Background()
	handler := bugtrackslog.Option{
		LogLevel: []slog.Level{slog.LevelWarn, slog.LevelInfo, slog.LevelError, bugtrackslog.LevelFatal},
	}.NewBugTrackHandler(ctx)
	logger := slog.New(handler)
	logger = logger.With("release", "v1.0.0")

	logger.
		With(
			slog.Group("user",
				slog.String("id", "user-123"),
				slog.Time("created_at", time.Now()),
			),
		).
		With("environment", "dev").
		With("error", fmt.Errorf("an error")).
		Error("a message")
}
