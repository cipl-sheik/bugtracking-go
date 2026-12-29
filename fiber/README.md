<p align="center">
  <a href="https://bugtrack.local" target="_blank" align="center">
    <picture>
      <source srcset="https://bugtrack-brand.storage.googleapis.com/bugtrack-logo-white.png" media="(prefers-color-scheme: dark)" />
      <img src="https://bugtrack-brand.storage.googleapis.com/bugtrack-wordmark-dark-280x84.png" alt="BugTrack" width="280">
    </picture>
  </a>
  <br />
</p>

# Official BugTrack fiber Handler for BugTrack-go SDK

**Godoc:** https://godoc.org/github.com/cipl-sheik/bugtracking-go/fiber

**Example:** https://github.com/cipl-sheik/bugtracking-go/tree/master/example/fiber

## Installation

```sh
go get github.com/cipl-sheik/bugtracking-go/fiber
```

```go
import (
	"fmt"
	"github.com/gofiber/fiber/v2"
	"github.com/cipl-sheik/bugtracking-go"
	bugtrackfiber "github.com/cipl-sheik/bugtracking-go/fiber"
	"github.com/gofiber/fiber/v2/utils"
)
```

To initialize BugTrack's handler, you need to initialize BugTrack itself beforehand

```go
if err := bugtrack.Init(bugtrack.ClientOptions{
	Dsn: "your-public-dsn",
}); err != nil {
	fmt.Printf("BugTrack initialization failed: %v\n", err)
}

// Create an instance of bugtrackfiber
bugtrackHandler := bugtrackfiber.New(bugtrackfiber.Options{})

// Once it's done, you can attach the handler as one of your middlewares
app := fiber.New()

app.Use(bugtrackHandler)

// And run it
app.Listen(":3000")
```

## Configuration

`bugtrackfiber` accepts a struct of `Options` that allows you to configure how the handler will behave.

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

`bugtrackfiber` attaches a request-specific `*bugtrack.Scope` and transaction to Fiber's user context. Pass `ctx.UserContext()` to capture functions such as `bugtrack.CaptureMessage` and `bugtrack.CaptureError` so request data, custom scope data, and trace information are applied to the event. In outer middleware or a custom error handler, use `bugtrackfiber.GetContext(ctx)` after the BugTrack middleware has returned.
Use `bugtrack.ScopeFromContext(ctx.UserContext())` when you need to add data that should be available to captures made during the request.

**Keep in mind that the request scope won't be available in middleware attached before `bugtrackfiber`!**

```go
// Later in the code
bugtrackHandler := bugtrackfiber.New(bugtrackfiber.Options{
    Repanic:         true,
    WaitForDelivery: true,
})

enhanceBugTrackEvent := func(ctx *fiber.Ctx) {
    bugtrack.ScopeFromContext(ctx.UserContext()).SetTag("someRandomTag", "maybeYouNeedIt")
    ctx.Next()
}

app := fiber.New()

app.Use(bugtrackHandler)

app.All("/foo", enhanceBugTrackEvent, func(ctx *fiber.Ctx) {
    panic("y tho")
})

app.All("/", func(ctx *fiber.Ctx) {
    scope := bugtrack.ScopeFromContext(ctx.UserContext())
    scope.SetTag("unwantedQuery", "someQueryDataMaybe")
    bugtrack.CaptureMessage(ctx.UserContext(), "User provided unwanted query string, but we recovered just fine")
    ctx.Status(fiber.StatusOK)
})

app.Listen(":3000")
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
