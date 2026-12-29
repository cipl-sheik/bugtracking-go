package main

import (
	"fmt"
	"net/http"

	"github.com/cipl-sheik/bugtracking-go"
	bugtrackgin "github.com/cipl-sheik/bugtracking-go/gin"
	"github.com/gin-gonic/gin"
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

	app := gin.Default()

	app.Use(bugtrackgin.New(bugtrackgin.Options{
		Repanic: true,
	}))

	app.Use(func(ctx *gin.Context) {
		bugtrack.ScopeFromContext(ctx.Request.Context()).SetTag("someRandomTag", "maybeYouNeedIt")
		ctx.Next()
	})

	app.GET("/", func(ctx *gin.Context) {
		captureCtx, captureScope := bugtrack.WithScope(ctx.Request.Context())
		captureScope.SetTag("unwantedQuery", "someQueryDataMaybe")
		bugtrack.CaptureMessage(captureCtx, "User provided unwanted query string, but we recovered just fine")
		ctx.Status(http.StatusOK)
	})

	app.GET("/foo", func(ctx *gin.Context) {
		// bugtrackgin handler will catch it just fine, and because we attached "someRandomTag"
		// in the middleware before, it will be sent through as well
		panic("y tho")
	})

	_ = app.Run(":3000")
}
