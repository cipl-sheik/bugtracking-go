<p align="center">
  <a href="https://bugtrack.local" target="_blank" align="center">
    <picture>
      <source srcset="https://bugtrack-brand.storage.googleapis.com/bugtrack-logo-white.png" media="(prefers-color-scheme: dark)" />
      <img src="https://bugtrack-brand.storage.googleapis.com/bugtrack-wordmark-dark-280x84.png" alt="BugTrack" width="280">
    </picture>
  </a>
  <br />
</p>

# Official BugTrack Fiber v3 Handler for BugTrack-go SDK

**Godoc:** https://godoc.org/github.com/cipl-sheik/bugtracking-go/fiberv3

## Installation

```sh
go get github.com/cipl-sheik/bugtracking-go/fiberv3
```

```go
import (
	"fmt"
	fiber "github.com/gofiber/fiber/v3"
	"github.com/cipl-sheik/bugtracking-go"
	bugtrackfiber "github.com/cipl-sheik/bugtracking-go/fiberv3"
)
```

To initialize BugTrack's handler, you need to initialize BugTrack itself beforehand.

```go
if err := bugtrack.Init(bugtrack.ClientOptions{
	Dsn: "your-public-dsn",
}); err != nil {
	fmt.Printf("BugTrack initialization failed: %v\n", err)
}

bugtrackHandler := bugtrackfiber.New(bugtrackfiber.Options{})

app := fiber.New()
app.Use(bugtrackHandler)
app.Listen(":3000")
```

## Configuration

`bugtrackfiber` accepts a struct of `Options` that allows you to configure how the handler will behave.

```go
// Repanic configures whether BugTrack should repanic after recovery, in most cases it should be set to false,
// as fasthttp doesn't include its own Recovery handler.
Repanic bool
// WaitForDelivery configures whether you want to block the request before moving forward with the response.
// Because fasthttp doesn't include its own `Recovery` handler, it will restart the application,
// and event won't be delivered otherwise.
WaitForDelivery bool
// Timeout for the event delivery requests.
Timeout time.Duration
```

## Usage

`bugtrackfiber` attaches a request-specific `*bugtrack.Scope` and transaction to Fiber's standard Go context. Pass `ctx.Context()` to capture functions such as `bugtrack.CaptureMessage` and `bugtrack.CaptureError` so request data, custom scope data, and trace information are applied to the event. In outer middleware or a custom error handler, use `bugtrackfiber.GetContext(ctx)` after the BugTrack middleware has returned.
Use `bugtrack.ScopeFromContext(ctx.Context())` when you need to add data that should be available to captures made during the request.

**Keep in mind that the request scope won't be available in middleware attached before `bugtrackfiber`.**

```go
bugtrackHandler := bugtrackfiber.New(bugtrackfiber.Options{
	Repanic:         true,
	WaitForDelivery: true,
})

enhanceBugTrackEvent := func(ctx fiber.Ctx) error {
	bugtrack.ScopeFromContext(ctx.Context()).SetTag("someRandomTag", "maybeYouNeedIt")
	return ctx.Next()
}

app := fiber.New()
app.Use(bugtrackHandler)

app.All("/foo", enhanceBugTrackEvent, func(ctx fiber.Ctx) error {
	panic("y tho")
})

app.All("/", func(ctx fiber.Ctx) error {
	scope := bugtrack.ScopeFromContext(ctx.Context())
	scope.SetTag("unwantedQuery", "someQueryDataMaybe")
	bugtrack.CaptureMessage(ctx.Context(), "User provided unwanted query string, but we recovered just fine")
	return ctx.SendStatus(fiber.StatusOK)
})

app.Listen(":3000")
```

### Accessing Context in `BeforeSend` callback

```go
bugtrack.Init(bugtrack.ClientOptions{
	Dsn: "your-public-dsn",
	BeforeSend: func(event *bugtrack.Event, hint *bugtrack.EventHint) *bugtrack.Event {
		if hint.Request != nil {
			fmt.Println(hint.Request.Host)
		}
		return event
	},
})
```
