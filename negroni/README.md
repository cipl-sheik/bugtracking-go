<p align="center">
  <a href="https://bugtrack.local" target="_blank" align="center">
    <picture>
      <source srcset="https://bugtrack-brand.storage.googleapis.com/bugtrack-logo-white.png" media="(prefers-color-scheme: dark)" />
      <img src="https://bugtrack-brand.storage.googleapis.com/bugtrack-wordmark-dark-280x84.png" alt="BugTrack" width="280">
    </picture>
  </a>
  <br />
</p>

# Official BugTrack Negroni Handler for BugTrack-go SDK

**go.dev:** https://pkg.go.dev/github.com/cipl-sheik/bugtracking-go/negroni

**Example:** https://github.com/cipl-sheik/bugtracking-go/tree/master/_examples/negroni

## Installation

```sh
go get github.com/cipl-sheik/bugtracking-go/negroni
```

```go
import (
    "fmt"
    "net/http"

    "github.com/cipl-sheik/bugtracking-go"
    bugtracknegroni "github.com/cipl-sheik/bugtracking-go/negroni"
    "github.com/urfave/negroni"
)

// To initialize BugTrack's handler, you need to initialize BugTrack itself beforehand
if err := bugtrack.Init(bugtrack.ClientOptions{
    Dsn: "your-public-dsn",
}); err != nil {
    fmt.Printf("BugTrack initialization failed: %v\n", err)
}

// Then create your app
app := negroni.Classic()

// Once it's done, you can attach the handler as one of your middleware
app.Use(bugtracknegroni.New(bugtracknegroni.Options{}))

// Set up routes
mux := http.NewServeMux()

mux.HandleFunc("/", func(rw http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "Hello world!")
})

app.UseHandler(mux)

// And run it
http.ListenAndServe(":3000", app)
```

## Configuration

`bugtracknegroni` accepts a struct of `Options` that allows you to configure how the handler will behave.

Currently it respects 3 options:

```go
// Whether BugTrack should repanic after recovery, in most cases it should be set to true,
// as negroni.Classic includes its own Recovery middleware that handles http responses.
Repanic         bool
// Whether you want to block the request before moving forward with the response.
// Because Negroni's default `Recovery` handler doesn't restart the application,
// it's safe to either skip this option or set it to `false`.
WaitForDelivery bool
// Timeout for the event delivery requests.
Timeout         time.Duration
```

## Usage

`bugtracknegroni` attaches a request-specific `*bugtrack.Scope` and transaction to the request context. Pass `r.Context()` to capture functions such as `bugtrack.CaptureMessage` and `bugtrack.CaptureError` so request data, custom scope data, and trace information are applied to the event.
Use `bugtrack.ScopeFromContext(r.Context())` when you need to add data that should be available to captures made during the request.

**Keep in mind that the request scope won't be available in middleware attached before `bugtracknegroni`!**

```go
app := negroni.Classic()

app.Use(bugtracknegroni.New(bugtracknegroni.Options{
    Repanic: true,
}))

app.Use(negroni.HandlerFunc(func(rw http.ResponseWriter, r *http.Request, next http.HandlerFunc) {
    bugtrack.ScopeFromContext(r.Context()).SetTag("someRandomTag", "maybeYouNeedIt")
    next(rw, r)
}))

mux := http.NewServeMux()

mux.HandleFunc("/", func(rw http.ResponseWriter, r *http.Request) {
    scope := bugtrack.ScopeFromContext(r.Context())
    scope.SetTag("unwantedQuery", "someQueryDataMaybe")
    bugtrack.CaptureMessage(r.Context(), "User provided unwanted query string, but we recovered just fine")
    rw.WriteHeader(http.StatusOK)
})

mux.HandleFunc("/foo", func(rw http.ResponseWriter, r *http.Request) {
    // bugtracknagroni handler will catch it just fine. Also, because we attached "someRandomTag"
    // in the middleware before, it will be sent through as well
    panic("y tho")
})

app.UseHandler(mux)

http.ListenAndServe(":3000", app)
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

## Using Negroni's `PanicHandlerFunc` Option

Negroni provides an option called `PanicHandlerFunc`, which lets you "plug-in" to its default `Recovery` middleware.

`bugtracknegroni` exports a very barebones implementation, which utilizes it, so if you don't need anything else than just reporting panics to BugTrack,
you can use it instead, as it's just one line of code!

You can still use `BeforeSend` and event processors to modify data before delivering it to BugTrack, using this method as well.

```go
app := negroni.New()

recovery := negroni.NewRecovery()
recovery.PanicHandlerFunc = bugtracknegroni.PanicHandlerFunc

app.Use(recovery)

mux := http.NewServeMux()
mux.HandleFunc("/", func(w http.ResponseWriter, req *http.Request) {
    panic("y tho")
})

app.UseHandler(mux)

http.ListenAndServe(":3000", app)
```
