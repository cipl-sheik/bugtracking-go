package main

import (
	"context"
	"fmt"
	"time"

	"github.com/cipl-sheik/bugtracking-go"
)

func main() {
	_ = bugtrack.Init(bugtrack.ClientOptions{
		Dsn:   "https://hello@example.com/1337",
		Debug: true,
	})

	bugtrack.CaptureMessage(context.Background(), "Event #1")
	bugtrack.CaptureMessage(context.Background(), "Event #2")
	bugtrack.CaptureMessage(context.Background(), "Event #3")

	go func() {
		bugtrack.CaptureMessage(context.Background(), "Event #4")
		bugtrack.CaptureMessage(context.Background(), "Event #5")
	}()

	fmt.Println("=> Flushing transport buffer")

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*2)
	defer cancel()

	if bugtrack.Flush(ctx) {
		fmt.Println("=> All queued events delivered!")
	} else {
		fmt.Println("=> Flush timeout reached")
	}
}
