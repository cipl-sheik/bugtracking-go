package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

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

func recoverHandler() {
	defer bugtrack.Recover(context.Background(), nil)
	panic("ups")
}

func beforeSend() {
	bugtrack.CaptureMessage(context.Background(), "Drop me!")
}

func captureMessage() {
	bugtrack.CaptureMessage(context.Background(), "say what again. SAY WHAT again")
}

func configureGlobalScope() {
	scope := bugtrack.GlobalScope()
	scope.SetTag("oristhis", "justfantasy")
	scope.SetTag("isthis", "reallife")
	scope.SetLevel(bugtrack.LevelFatal)
	scope.SetUser(bugtrack.User{
		ID: "1337",
	})
}

func withScope() {
	ctx, scope := bugtrack.WithScope(context.Background())
	scope.SetLevel(bugtrack.LevelFatal)
	bugtrack.CaptureError(ctx, errors.New("say what again. SAY WHAT again"))
}

func addBreadcrumbs() {
	ctx, _ := bugtrack.WithScope(context.Background())
	bugtrack.AddBreadcrumb(ctx, &bugtrack.Breadcrumb{
		Message: "Random breadcrumb 1",
	})

	bugtrack.AddBreadcrumb(ctx, &bugtrack.Breadcrumb{
		Message: "Random breadcrumb 2",
	})

	bugtrack.AddBreadcrumb(ctx, &bugtrack.Breadcrumb{
		Message: "Random breadcrumb 3",
	})

	bugtrack.CaptureMessage(ctx, "say what again. SAY WHAT again")
}

func setTags() {
	ctx, scope := bugtrack.WithScope(context.Background())
	scope.SetTags(map[string]string{
		"istillcant": "42",
		"believe":    "that",
	})
	scope.SetTags(map[string]string{
		"italready": "works",
		"just":      "likethat",
	})

	event := bugtrack.NewEvent()
	event.Message = "say what again. SAY WHAT again"
	bugtrack.CaptureEvent(ctx, event)
}

type CustomComplexError struct {
	Message      string
	AnswerToLife int
}

func (e CustomComplexError) Error() string {
	return "CustomComplexError: " + e.Message
}

func (e CustomComplexError) GimmeMoreData() string {
	return strconv.Itoa(e.AnswerToLife)
}

func eventHint() {
	bugtrack.CaptureError(context.Background(), CustomComplexError{Message: "Captured", AnswerToLife: 42})
}

func main() {
	if err := bugtrack.Init(bugtrack.ClientOptions{
		Debug:        true,
		Dsn:          "https://hello@example.com/1337",
		IgnoreErrors: []string{"^(?i)drop me"},
		BeforeSend: func(event *bugtrack.Event, hint *bugtrack.EventHint) *bugtrack.Event {
			if ex, ok := hint.OriginalError.(CustomComplexError); ok {
				event.Message = event.Message + " - " + ex.GimmeMoreData()
			}

			fmt.Printf("%s\n\n", prettyPrint(event))

			return event
		},
		BeforeBreadcrumb: func(breadcrumb *bugtrack.Breadcrumb, _ bugtrack.BreadcrumbHint) *bugtrack.Breadcrumb {
			if breadcrumb.Message == "Random breadcrumb 3" {
				breadcrumb.Message = "Not so random breadcrumb 3"
			}

			fmt.Printf("%s\n\n", prettyPrint(breadcrumb))

			return breadcrumb
		},
		SampleRate: new(1.0),
		Transport:  &devNullTransport{},
		Integrations: func(integrations []bugtrack.Integration) []bugtrack.Integration {
			return append(integrations, integrations[1])
		},
	}); err != nil {
		panic(err)
	}

	beforeSend()
	configureGlobalScope()
	withScope()
	captureMessage()
	addBreadcrumbs()
	setTags()
	recoverHandler()
	eventHint()
}
