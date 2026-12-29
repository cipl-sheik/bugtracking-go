package main

import (
	"context"
	"log"
	"time"

	"github.com/cipl-sheik/bugtracking-go"
)

func main() {
	bugtrackSyncTransport := bugtrack.NewHTTPSyncTransport()
	bugtrackSyncTransport.Timeout = time.Second * 3

	_ = bugtrack.Init(bugtrack.ClientOptions{
		Dsn:       "https://hello@example.com/1337",
		Debug:     true,
		Transport: bugtrackSyncTransport,
	})

	go func() {
		bugtrack.CaptureMessage(context.Background(), "Event #1")
		log.Println(1)
		bugtrack.CaptureMessage(context.Background(), "Event #2")
		log.Println(2)
	}()

	bugtrack.CaptureMessage(context.Background(), "Event #3")
	log.Println(3)
	bugtrack.CaptureMessage(context.Background(), "Event #4")
	log.Println(4)
	bugtrack.CaptureMessage(context.Background(), "Event #5")
	log.Println(5)

	go func() {
		bugtrack.CaptureMessage(context.Background(), "Event #6")
		log.Println(6)
		bugtrack.CaptureMessage(context.Background(), "Event #7")
		log.Println(7)
	}()
}
