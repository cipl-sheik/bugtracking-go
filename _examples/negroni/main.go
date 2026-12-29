package main

import (
	"fmt"
	"net/http"

	bugtracknegroni "github.com/cipl-sheik/bugtracking-go/negroni"

	"github.com/cipl-sheik/bugtracking-go"
	"github.com/urfave/negroni/v3"
)

func main() {
	_ = bugtrack.Init(bugtrack.ClientOptions{
		Dsn: "",
		BeforeSend: func(event *bugtrack.Event, hint *bugtrack.EventHint) *bugtrack.Event {
			if hint.Request != nil {
				// You have access to the original Request
				fmt.Println(hint.Request)
			}
			fmt.Println(event)
			return event
		},
		Debug:            true,
		AttachStacktrace: true,
	})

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
		captureCtx, captureScope := bugtrack.WithScope(r.Context())
		captureScope.SetTag("unwantedQuery", "someQueryDataMaybe")
		bugtrack.CaptureMessage(captureCtx, "User provided unwanted query string, but we recovered just fine")
		rw.WriteHeader(http.StatusOK)
	})

	mux.HandleFunc("/foo", func(rw http.ResponseWriter, r *http.Request) {
		// bugtracknagroni handler will catch it just fine, and because we attached "someRandomTag"
		// in the middleware before, it will be sent through as well
		panic("y tho")
	})

	app.UseHandler(mux)

	_ = http.ListenAndServe(":3000", app)
}
