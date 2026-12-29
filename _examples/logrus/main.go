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

	err := bugtrack.Init(bugtrack.ClientOptions{
		Dsn: "your-public-dsn",
		BeforeSend: func(event *bugtrack.Event, hint *bugtrack.EventHint) *bugtrack.Event {
			if hint.Request != nil {
				// You have access to the original Request
				fmt.Println(hint.Request)
			}
			fmt.Println(event)
			return event
		},
		// need to have logs enabled
		Debug:            true,
		AttachStacktrace: true,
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
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		logHook.Flush(ctx)
	}()
	logger.AddHook(logHook)

	// Flushes before calling os.Exit(1) when using logger.Fatal
	// (else all defers are not called, and BugTrack does not have time to send the log)
	logrus.RegisterExitHandler(func() {
		flushCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		logHook.Flush(flushCtx)
		cancel()
	})

	// Log a InfoLevel entry STDERR which is sent as a log to BugTrack
	logger.Infof("Application has started")

	// Log an error to STDERR which is also sent to BugTrack as a log
	logger.Errorf("oh no!")

	// Log a fatal error to STDERR, which sends a log to BugTrack and terminates the application
	logger.Fatalf("can't continue...")
}
