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
		Dsn: "your-bugtrack-dsn",
	})
	if err != nil {
		panic(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		bugtrack.Flush(ctx)
	}()

	// Create the BugTrack core
	ctx := context.Background()
	bugtrackCore := bugtrackzap.NewBugTrackCore(ctx, bugtrackzap.Option{
		Level: []zapcore.Level{ // define capture levels
			zapcore.InfoLevel,
			zapcore.WarnLevel,
			zapcore.ErrorLevel,
		},
		AddCaller: true,
	})

	logger := zap.New(bugtrackCore)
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
