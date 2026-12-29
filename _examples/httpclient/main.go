package main

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/cipl-sheik/bugtracking-go"
	bugtrackhttpclient "github.com/cipl-sheik/bugtracking-go/httpclient"
)

func main() {
	_ = bugtrack.Init(bugtrack.ClientOptions{
		Dsn:              "",
		TracesSampleRate: new(1.0),
		BeforeSend: func(event *bugtrack.Event, hint *bugtrack.EventHint) *bugtrack.Event {
			fmt.Println(event)
			return event
		},
		BeforeSendTransaction: func(transaction *bugtrack.Transaction, hint *bugtrack.EventHint) *bugtrack.Transaction {
			fmt.Println(transaction)
			return transaction
		},
		Debug: true,
	})

	// With custom HTTP client
	ctx, _ := bugtrack.WithScope(context.Background())
	httpClient := &http.Client{
		Transport: bugtrackhttpclient.NewBugTrackRoundTripper(nil),
	}

	err := getExamplePage(ctx, httpClient)
	if err != nil {
		panic(err)
	}
}

func getExamplePage(ctx context.Context, httpClient *http.Client) error {
	ctx, span := bugtrack.StartSpan(ctx, "getExamplePage")
	defer span.Finish()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://example.com", nil)
	if err != nil {
		return err
	}

	response, err := httpClient.Do(request)
	if err != nil {
		return err
	}
	defer func() {
		if response.Body != nil {
			_ = response.Body.Close()
		}
	}()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}

	fmt.Println(string(body))

	return nil
}
