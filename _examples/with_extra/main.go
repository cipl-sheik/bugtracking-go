package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cipl-sheik/bugtracking-go"
	"github.com/cipl-sheik/bugtracking-go/protocol"
)

func prettyPrint(v any) string {
	pp, _ := json.MarshalIndent(v, "", "  ")
	return string(pp)
}

type devNullTransport struct{}

func (t *devNullTransport) Configure(options bugtrack.ClientOptions) {
	dsn, _ := protocol.NewDsn(options.Dsn)
	fmt.Println()
	fmt.Println("Envelope Endpoint:", dsn.GetAPIURL())
	fmt.Println("Headers:", dsn.RequestHeaders(bugtrack.SDKVersion))
	fmt.Println()
}
func (t *devNullTransport) SendEnvelope(_ context.Context, _ *protocol.Envelope) error {
	fmt.Println("Faked Transport")
	return nil
}

func (t *devNullTransport) Flush(ctx context.Context) bool {
	return true
}

func (t *devNullTransport) Close() {}

type CustomComplexError struct {
	Message  string
	MoreData map[string]string
}

func (e CustomComplexError) Error() string {
	return "CustomComplexError: " + e.Message
}

func (e CustomComplexError) GimmeMoreData() map[string]string {
	return e.MoreData
}

func addErrorContext(event *bugtrack.Event, values map[string]string) {
	data := event.Contexts["custom_error"]
	if data == nil {
		data = bugtrack.Context{}
	}
	for key, value := range values {
		data[key] = value
	}
	event.Contexts["custom_error"] = data
}

type ExtractExtra struct{}

func (ee ExtractExtra) Name() string {
	return "ExtractExtra"
}

func (ee ExtractExtra) SetupOnce(client *bugtrack.Client) {
	client.AddEventProcessor(func(event *bugtrack.Event, hint *bugtrack.EventHint) *bugtrack.Event {
		if ex, ok := hint.OriginalError.(CustomComplexError); ok {
			addErrorContext(event, ex.GimmeMoreData())
		}

		return event
	})
}

func main() {
	if err := bugtrack.Init(bugtrack.ClientOptions{
		Debug: true,
		Dsn:   "https://hello@example.com/1337",
		BeforeSend: func(event *bugtrack.Event, hint *bugtrack.EventHint) *bugtrack.Event {
			// Solution 1 (use beforeSend, which will be applied to
			// error events and is usually application specific):
			if ex, ok := hint.OriginalError.(CustomComplexError); ok {
				addErrorContext(event, ex.GimmeMoreData())
			}

			fmt.Printf("%s\n\n", prettyPrint(event.Contexts["custom_error"]))

			return event
		},
		Transport: &devNullTransport{},

		// Solution 2 (use custom integration, which will be
		// applied to all events, can be extracted as a
		// separate utility, and reused across projects):
		Integrations: func(integrations []bugtrack.Integration) []bugtrack.Integration {
			return append(integrations, new(ExtractExtra))
		},
	}); err != nil {
		panic(err)
	}

	// Solution 3 (use a global scope event processor for all events):
	bugtrack.GlobalScope().AddEventProcessor(func(event *bugtrack.Event, hint *bugtrack.EventHint) *bugtrack.Event {
		if ex, ok := hint.OriginalError.(CustomComplexError); ok {
			addErrorContext(event, ex.GimmeMoreData())
		}

		return event
	})

	errWithExtra := CustomComplexError{
		Message: "say what again. SAY WHAT again",
		MoreData: map[string]string{
			"say": "wat",
		},
	}

	bugtrack.CaptureError(context.Background(), errWithExtra)
}
