package main

import (
	"context"
	"fmt"

	"github.com/cipl-sheik/bugtracking-go"
	bugtrackfasthttp "github.com/cipl-sheik/bugtracking-go/fasthttp"
	"github.com/valyala/fasthttp"
)

func enhanceBugTrackEvent(handler fasthttp.RequestHandler) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		requestCtx := bugtrackfasthttp.GetContext(ctx)
		bugtrack.ScopeFromContext(requestCtx).SetTag("someRandomTag", "maybeYouNeedIt")

		expensiveThing := func(ctx context.Context) error {
			_, span := bugtrack.StartSpan(ctx, "expensive_thing")
			defer span.Finish()
			// do resource intensive thing
			return nil
		}

		err := expensiveThing(requestCtx)
		if err != nil {
			bugtrack.CaptureError(requestCtx, err)
		}

		handler(ctx)
	}
}

func main() {
	_ = bugtrack.Init(bugtrack.ClientOptions{
		Dsn: "",
		BeforeSend: func(event *bugtrack.Event, hint *bugtrack.EventHint) *bugtrack.Event {
			if hint.Request != nil {
				// You have access to the request
				fmt.Println(hint.Request.Host)
			}
			fmt.Println(event)
			return event
		},
		Debug:            true,
		AttachStacktrace: true,
	})

	bugtrackHandler := bugtrackfasthttp.New(bugtrackfasthttp.Options{})

	defaultHandler := func(ctx *fasthttp.RequestCtx) {
		requestCtx := bugtrackfasthttp.GetContext(ctx)
		captureCtx, captureScope := bugtrack.WithScope(requestCtx)
		captureScope.SetTag("unwantedQuery", "someQueryDataMaybe")
		bugtrack.CaptureMessage(captureCtx, "User provided unwanted query string, but we recovered just fine")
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
}
