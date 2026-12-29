package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/cipl-sheik/bugtracking-go"
	bugtrackecho "github.com/cipl-sheik/bugtracking-go/echo"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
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
		captureCtx, captureScope := bugtrack.WithScope(ctx.Request().Context())
		captureScope.SetTag("unwantedQuery", "someQueryDataMaybe")
		bugtrack.CaptureMessage(captureCtx, "User provided unwanted query string, but we recovered just fine")

		expensiveThing := func(ctx context.Context) error {
			_, span := bugtrack.StartSpan(ctx, "expensive_thing")
			defer span.Finish()
			// do resource intensive thing
			return nil
		}

		err := expensiveThing(ctx.Request().Context())
		if err != nil {
			return err
		}

		return ctx.String(http.StatusOK, "Hello, World!")
	})

	app.GET("/foo", func(ctx *echo.Context) error {
		// bugtrackecho handler will catch it just fine, and because we attached "someRandomTag"
		// in the middleware before, it will be sent through as well
		panic("y tho")
	})

	log.Fatal(app.Start(":3000"))
}
