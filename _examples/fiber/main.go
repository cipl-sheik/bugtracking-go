package main

import (
	"fmt"

	"github.com/cipl-sheik/bugtracking-go"
	bugtrackfiber "github.com/cipl-sheik/bugtracking-go/fiber"
	"github.com/gofiber/fiber/v2"
)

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

	// Later in the code
	bugtrackHandler := bugtrackfiber.New(bugtrackfiber.Options{
		Repanic:         true,
		WaitForDelivery: true,
	})

	enhanceBugTrackEvent := func(ctx *fiber.Ctx) error {
		bugtrack.ScopeFromContext(ctx.UserContext()).SetTag("someRandomTag", "maybeYouNeedIt")
		return ctx.Next()
	}

	app := fiber.New()

	app.Use(bugtrackHandler)

	app.All("/foo", enhanceBugTrackEvent, func(c *fiber.Ctx) error {
		panic("y tho")
	})

	app.All("/", func(ctx *fiber.Ctx) error {
		captureCtx, captureScope := bugtrack.WithScope(ctx.UserContext())
		captureScope.SetTag("unwantedQuery", "someQueryDataMaybe")
		bugtrack.CaptureMessage(captureCtx, "User provided unwanted query string, but we recovered just fine")
		return ctx.SendStatus(fiber.StatusOK)
	})

	if err := app.Listen(":3000"); err != nil {
		panic(err)
	}
}
