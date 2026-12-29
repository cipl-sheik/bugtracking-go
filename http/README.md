<p align="center">
  <a href="https://bugtrack.local" target="_blank" align="center">
    <picture>
      <source srcset="https://bugtrack-brand.storage.googleapis.com/bugtrack-logo-white.png" media="(prefers-color-scheme: dark)" />
      <img src="https://bugtrack-brand.storage.googleapis.com/bugtrack-wordmark-dark-280x84.png" alt="BugTrack" width="280">
    </picture>
  </a>
  <br />
</p>

# Official BugTrack net/http Handler for BugTrack-go SDK

**go.dev:** https://pkg.go.dev/github.com/cipl-sheik/bugtracking-go/http

**Example:** https://github.com/cipl-sheik/bugtracking-go/tree/master/_examples/http

## Installation

```sh
go get github.com/cipl-sheik/bugtracking-go/http
```

```go
import (
    "fmt"
    "net/http"

    "github.com/cipl-sheik/bugtracking-go"
    bugtrackhttp "github.com/cipl-sheik/bugtracking-go/http"
)

// To initialize BugTrack's handler, you need to initialize BugTrack itself beforehand
if err := bugtrack.Init(bugtrack.ClientOptions{
    Dsn: "your-public-dsn",
}); err != nil {
    fmt.Printf("BugTrack initialization failed: %v\n", err)
}

// Create an instance of bugtrackhttp
bugtrackHandler := bugtrackhttp.New(bugtrackhttp.Options{})

// Once it's done, you can setup routes and attach the handler as one of your middleware
http.Handle("/", bugtrackHandler.Handle(&handler{}))
http.HandleFunc("/foo", bugtrackHandler.HandleFunc(func(rw http.ResponseWriter, r *http.Request) {
    panic("y tho")
}))

fmt.Println("Listening and serving HTTP on :3000")

// And run it
if err := http.ListenAndServe(":3000", nil); err != nil {
    panic(err)
}
```

## Configuration

`bugtrackhttp` accepts a struct of `Options` that allows you to configure how the handler will behave.

Currently it respects 3 options:

```go
// Whether BugTrack should repanic after recovery, in most cases it should be set to true,
// and you should gracefully handle http responses.
Repanic         bool
// Whether you want to block the request before moving forward with the response.
// Useful, when you want to restart the process after it panics.
WaitForDelivery bool
// Timeout for the event delivery requests.
Timeout         time.Duration
```

## Usage

`bugtrackhttp` attaches a request-specific `*bugtrack.Scope` and transaction to the request context. HTTP responses with status codes 400-599, including 401, 403, and 404, are reported as issues. Pass `r.Context()` to capture functions such as `bugtrack.CaptureMessage` and `bugtrack.CaptureError` so request data, custom scope data, and trace information are applied to the event.
Use `bugtrack.ScopeFromContext(r.Context())` when you need to add data that should be available to captures made during the request.

**Keep in mind that the request scope won't be available in middleware attached before `bugtrackhttp`!**

```go
type handler struct{}

func (h *handler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	scope := bugtrack.ScopeFromContext(ctx)
	scope.SetTag("unwantedQuery", "someQueryDataMaybe")
	bugtrack.CaptureMessage(ctx, "User provided unwanted query string, but we recovered just fine")
	rw.WriteHeader(http.StatusOK)
}

func enhanceBugTrackEvent(handler http.HandlerFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		bugtrack.ScopeFromContext(r.Context()).SetTag("someRandomTag", "maybeYouNeedIt")
		handler(rw, r)
	}
}

// Later in the code

bugtrackHandler := bugtrackhttp.New(bugtrackhttp.Options{
    Repanic: true,
})

http.Handle("/", bugtrackHandler.Handle(&handler{}))
http.HandleFunc("/foo", bugtrackHandler.HandleFunc(
    enhanceBugTrackEvent(func(rw http.ResponseWriter, r *http.Request) {
        panic("y tho")
    }),
))

fmt.Println("Listening and serving HTTP on :3000")

if err := http.ListenAndServe(":3000", nil); err != nil {
    panic(err)
}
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
