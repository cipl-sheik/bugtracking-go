<p align="center">
  <a href="https://bugtrack.local" target="_blank" align="center">
    <picture>
      <source srcset="https://bugtrack-brand.storage.googleapis.com/bugtrack-logo-white.png" media="(prefers-color-scheme: dark)" />
      <img src="https://bugtrack-brand.storage.googleapis.com/bugtrack-wordmark-dark-280x84.png" alt="BugTrack" width="280">
    </picture>
  </a>
  <br />
</p>

# Official BugTrack Gin Handler for BugTrack-go SDK

**go.dev:** https://pkg.go.dev/github.com/cipl-sheik/bugtracking-go/gin

**Example:** https://github.com/cipl-sheik/bugtracking-go/tree/master/_examples/gin

## Installation

```sh
go get github.com/cipl-sheik/bugtracking-go/gin
```

```go
import (
    "fmt"
    "net/http"

    "github.com/cipl-sheik/bugtracking-go"
    bugtrackgin "github.com/cipl-sheik/bugtracking-go/gin"
    "github.com/gin-gonic/gin"
)

// To initialize BugTrack's handler, you need to initialize BugTrack itself beforehand
if err := bugtrack.Init(bugtrack.ClientOptions{
    Dsn: "your-public-dsn",
}); err != nil {
    fmt.Printf("BugTrack initialization failed: %v\n", err)
}

// Then create your app
app := gin.Default()

// Once it's done, you can attach the handler as one of your middleware
app.Use(bugtrackgin.New(bugtrackgin.Options{}))

// Set up routes
app.GET("/", func(ctx gin.Context) {
    ctx.String(http.StatusOK, "Hello world!")
})

// And run it
app.Run(":3000")
```

## Configuration

`bugtrackgin` accepts a struct of `Options` that allows you to configure how the handler will behave.

Currently it respects 3 options:

```go
// Whether BugTrack should repanic after recovery, in most cases it should be set to true,
// as gin.Default includes its own Recovery middleware that handles http responses.
Repanic         bool
// Whether you want to block the request before moving forward with the response.
// Because Gin's default `Recovery` handler doesn't restart the application,
// it's safe to either skip this option or set it to `false`.
WaitForDelivery bool
// Timeout for the event delivery requests.
Timeout         time.Duration
```

## Usage

`bugtrackgin` attaches a request-specific `*bugtrack.Scope` and transaction to the request context. Pass `ctx.Request.Context()` to capture functions such as `bugtrack.CaptureMessage` and `bugtrack.CaptureError` so request data, custom scope data, and trace information are applied to the event.
Use `bugtrack.ScopeFromContext(ctx.Request.Context())` when you need to add data that should be available to captures made during the request.

**Keep in mind that the request scope won't be available in middleware attached before `bugtrackgin`!**

```go
app := gin.Default()

app.Use(bugtrackgin.New(bugtrackgin.Options{
    Repanic: true,
}))

app.Use(func(ctx *gin.Context) {
    bugtrack.ScopeFromContext(ctx.Request.Context()).SetTag("someRandomTag", "maybeYouNeedIt")
    ctx.Next()
})

app.GET("/", func(ctx *gin.Context) {
    scope := bugtrack.ScopeFromContext(ctx.Request.Context())
    scope.SetTag("unwantedQuery", "someQueryDataMaybe")
    bugtrack.CaptureMessage(ctx.Request.Context(), "User provided unwanted query string, but we recovered just fine")
    ctx.Status(http.StatusOK)
})

app.GET("/foo", func(ctx *gin.Context) {
    // bugtrackgin handler will catch it just fine. Also, because we attached "someRandomTag"
    // in the middleware before, it will be sent through as well
    panic("y tho")
})

app.Run(":3000")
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
