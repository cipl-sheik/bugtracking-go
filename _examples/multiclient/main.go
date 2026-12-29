package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cipl-sheik/bugtracking-go"
)

type pickleIntegration struct{}

func (pi *pickleIntegration) Name() string {
	return "PickleIntegration"
}

func (pi *pickleIntegration) SetupOnce(client *bugtrack.Client) {
	client.AddEventProcessor(pi.processor)
}

func (pi *pickleIntegration) processor(event *bugtrack.Event, hint *bugtrack.EventHint) *bugtrack.Event {
	event.Message = fmt.Sprintf("PickleRick Says: %s", event.Message)
	return event
}

func main() {
	client1, _ := bugtrack.NewClient(bugtrack.ClientOptions{
		Dsn: "https://hello@example.com/1",
		BeforeSend: func(event *bugtrack.Event, hint *bugtrack.EventHint) *bugtrack.Event {
			log.Println(event.Message)
			return nil
		},
		Integrations: func(integrations []bugtrack.Integration) []bugtrack.Integration {
			return append(integrations, &pickleIntegration{})
		},
	})
	ctx1, _ := bugtrack.WithScope(context.Background())
	ctx1 = bugtrack.ContextWithClient(ctx1, client1)

	client2, _ := bugtrack.NewClient(bugtrack.ClientOptions{
		Dsn: "https://hello@example.com/2",
		BeforeSend: func(event *bugtrack.Event, hint *bugtrack.EventHint) *bugtrack.Event {
			log.Println(event.Message)
			return nil
		},
	})
	ctx2, _ := bugtrack.WithScope(context.Background())
	ctx2 = bugtrack.ContextWithClient(ctx2, client2)

	bugtrack.CaptureMessage(ctx1, "Client 1: altered message by pickleIntegration")
	bugtrack.CaptureMessage(ctx2, "Client 2: _NOT_ altered message by pickleIntegration")
}
