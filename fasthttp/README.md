<p align="center">
  <a href="https://bugtrack.local" target="_blank" align="center">
    <picture>
      <source srcset="https://bugtrack-brand.storage.googleapis.com/bugtrack-logo-white.png" media="(prefers-color-scheme: dark)" />
      <img src="https://bugtrack-brand.storage.googleapis.com/bugtrack-wordmark-dark-280x84.png" alt="BugTrack" width="280">
    </picture>
  </a>
  <br />
</p>

# Official BugTrack fasthttp Handler for BugTrack-go SDK

**go.dev:** https://pkg.go.dev/github.com/cipl-sheik/bugtracking-go/fasthttp

**Example:** https://github.com/cipl-sheik/bugtracking-go/tree/master/_examples/fasthttp

## Installation

```sh
go get github.com/cipl-sheik/bugtracking-go/fasthttp
```

```go
import (
	"fmt"
	"net/http"

	"github.com/cipl-sheik/bugtracking-go"
	bugtrackfasthttp "github.com/cipl-sheik/bugtracking-go/fasthttp"
)

// To initialize BugTrack's handler, you need to initialize BugTrack itself beforehand
if err := bugtrack.Init(bugtrack.ClientOptions{
	Dsn: "your-public-dsn",
}); err != nil {
	fmt.Printf("BugTrack initialization failed: %v\n", err)
}

// Create an instance of bugtrackfasthttp
bugtrackHandler := bugtrackfasthttp.New(bugtrackfasthttp.Options{})

// Once it's done, you can attach the handler as one of your middlewares
fastHTTPHandler := bugtrackHandler.Handle(func(ctx *fasthttp.RequestCtx) {
	panic("y tho")
})

fmt.Println("Listening and serving HTTP on :3000")

// And run it
if err := fasthttp.ListenAndServe(":3000", fastHTTPHandler); err != nil {
	panic(err)
}
```

## Configuration

`bugtrackfasthttp` accepts a struct of `Options` that allows you to configure how the handler will behave.

Currently it respects 3 options:

```go
// Repanic configures whether BugTrack should repanic after recovery, in most cases it should be set to false,
// as fasthttp doesn't include it's own Recovery handler.
Repanic bool
// WaitForDelivery configures whether you want to block the request before moving forward with the response.
// Because fasthttp doesn't include it's own `Recovery` handler, it will restart the application,
// and event won't be delivered otherwise.
WaitForDelivery bool
// Timeout for the event delivery requests.
Timeout time.Duration
```

## Usage

`bugtrackfasthttp` stores a request-specific standard Go context containing a `*bugtrack.Scope` and transaction on `fasthttp.RequestCtx`. Pass `bugtrackfasthttp.GetContext(ctx)` to capture functions such as `bugtrack.CaptureMessage` and `bugtrack.CaptureError` so request data, custom scope data, and trace information are applied to the event.
Use `bugtrack.ScopeFromContext(bugtrackfasthttp.GetContext(ctx))` when you need to add data that should be available to captures made during the request.

**Keep in mind that the request scope won't be available in middleware attached before `bugtrackfasthttp`!**

```go
func enhanceBugTrackEvent(handler fasthttp.RequestHandler) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		bugtrack.ScopeFromContext(bugtrackfasthttp.GetContext(ctx)).SetTag("someRandomTag", "maybeYouNeedIt")
		handler(ctx)
	}
}

// Later in the code
bugtrackHandler := bugtrackfasthttp.New(bugtrackfasthttp.Options{
	Repanic: true,
	WaitForDelivery: true,
})

defaultHandler := func(ctx *fasthttp.RequestCtx) {
	scope := bugtrack.ScopeFromContext(bugtrackfasthttp.GetContext(ctx))
	scope.SetTag("unwantedQuery", "someQueryDataMaybe")
	bugtrack.CaptureMessage(bugtrackfasthttp.GetContext(ctx), "User provided unwanted query string, but we recovered just fine")
	ctx.SetStatusCode(fasthttp.StatusOK)
}

fooHandler := enhanceBugTrackEvent(func(ctx *fasthttp.RequestCtx) {
	panic("y tho")
})

fastHTTPHandler := func(ctx *fasthttp.RequestCtx) {
	switch string(ctx.Path()) {
	case "/foo":
		fooHandler(ctx)
	default:
		defaultHandler(ctx)
	}
}

fmt.Println("Listening and serving HTTP on :3000")

if err := fasthttp.ListenAndServe(":3000", bugtrackHandler.Handle(fastHTTPHandler)); err != nil {
	panic(err)
}
```

### Accessing Context in `BeforeSend` callback

```go
bugtrack.Init(bugtrack.ClientOptions{
	Dsn: "your-public-dsn",
	BeforeSend: func(event *bugtrack.Event, hint *bugtrack.EventHint) *bugtrack.Event {
		if hint.Request != nil {
			// You have access to the request
			fmt.Println(hint.Request.Host)
		}
		return event
	},
})
```
