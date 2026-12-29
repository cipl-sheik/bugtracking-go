<p align="center">
  <a href="https://bugtrack.local" target="_blank" align="center">
    <picture>
      <source srcset="https://bugtrack-brand.storage.googleapis.com/bugtrack-logo-white.png" media="(prefers-color-scheme: dark)" />
      <img src="https://bugtrack-brand.storage.googleapis.com/bugtrack-wordmark-dark-280x84.png" alt="BugTrack" width="280">
    </picture>
  </a>
  <br />
</p>

# Official BugTrack Echo Handler for BugTrack-go SDK

**go.dev:** https://pkg.go.dev/github.com/cipl-sheik/bugtracking-go/echo

**Example:** https://github.com/cipl-sheik/bugtracking-go/tree/master/_examples/echo

## Installation

```sh
go get github.com/cipl-sheik/bugtracking-go/echo
```

```go
import (
    "fmt"
	"log"
    "net/http"

    "github.com/cipl-sheik/bugtracking-go"
    bugtrackecho "github.com/cipl-sheik/bugtracking-go/echo"
    "github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

// To initialize BugTrack's handler, you need to initialize BugTrack itself beforehand
if err := bugtrack.Init(bugtrack.ClientOptions{
    Dsn: "your-public-dsn",
}); err != nil {
    fmt.Printf("BugTrack initialization failed: %v\n", err)
}

// Then create your app
app := echo.New()

app.Use(middleware.RequestLogger())
app.Use(middleware.Recover())

// Once it's done, you can attach the handler as one of your middleware
app.Use(bugtrackecho.New(bugtrackecho.Options{}))

// Set up routes
app.GET("/", func(ctx *echo.Context) error {
    return ctx.String(http.StatusOK, "Hello, World!")
})

// And run it
log.Fatal(app.Start(":3000"))
```

## Configuration

`bugtrackecho` accepts a struct of `Options` that allows you to configure how the handler will behave.

Currently it respects 3 options:

```go
// Repanic configures whether BugTrack should repanic after recovery, in most cases it should be set to true,
// as echo includes its own Recover middleware that handles http responses.
Repanic bool
// WaitForDelivery configures whether you want to block the request before moving forward with the response.
// Because Echo's `Recover` handler doesn't restart the application,
// it's safe to either skip this option or set it to `false`.
WaitForDelivery bool
// Timeout for the event delivery requests.
Timeout time.Duration
```

## Usage

`bugtrackecho` attaches a request-specific `*bugtrack.Scope` and transaction to the request context. Pass `ctx.Request().Context()` to capture functions such as `bugtrack.CaptureMessage` and `bugtrack.CaptureError` so request data, custom scope data, and trace information are applied to the event.
Use `bugtrack.ScopeFromContext(ctx.Request().Context())` when you need to add data that should be available to captures made during the request.

**Keep in mind that the request scope won't be available in middleware attached before `bugtrackecho`!**

```go
app := echo.New()

app.Use(middleware.RequestLogger())
app.Use(middleware.Recover())

app.Use(bugtrackecho.New(bugtrackecho.Options{
	Repanic: true,
}))

app.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
	return func(ctx *echo.Context) error {
		bugtrack.ScopeFromContext(ctx.Request().Context()).SetTag("someRandomTag", "maybeYouNeedIt")
		return next(ctx)
	}
})

app.GET("/", func(ctx *echo.Context) error {
	scope := bugtrack.ScopeFromContext(ctx.Request().Context())
	scope.SetTag("unwantedQuery", "someQueryDataMaybe")
	bugtrack.CaptureMessage(ctx.Request().Context(), "User provided unwanted query string, but we recovered just fine")
	return ctx.String(http.StatusOK, "Hello, World!")
})

app.GET("/foo", func(ctx *echo.Context) error {
	// bugtrackecho handler will catch it just fine. Also, because we attached "someRandomTag"
	// in the middleware before, it will be sent through as well
	panic("y tho")
})

log.Fatal(app.Start(":3000"))
```

### Accessing Request in `BeforeSend` callback

```go
bugtrack.Init(bugtrack.ClientOptions{
    Dsn: "your-public-dsn",
    BeforeSend: func(event *bugtrack.Event, hint *bugtrack.EventHint) *bugtrack.Event {
        if hint.Request != nil {
            // You have access to the original Request here
        }

        return event
    },
})
```
