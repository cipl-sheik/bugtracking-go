package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/cipl-sheik/bugtracking-go"
)

func prettyPrint(v any) string {
	pp, _ := json.MarshalIndent(v, "", "  ")
	return string(pp)
}

func fooErr() {
	barErr()
}

func barErr() {
	bazErr()
}

func bazErr() {
	panic(errors.New("sorry with error :("))
}

func fooMsg() {
	barMsg()
}

func barMsg() {
	bazMsg()
}

func bazMsg() {
	panic("sorry with message :(")
}

func main() {
	_ = bugtrack.Init(bugtrack.ClientOptions{
		Debug:            true,
		Dsn:              "https://hello@example.com/1337",
		AttachStacktrace: true,
		BeforeSend: func(e *bugtrack.Event, h *bugtrack.EventHint) *bugtrack.Event {
			fmt.Println(prettyPrint(e))
			return e
		},
	})

	scope := bugtrack.GlobalScope()
	scope.SetTag("oristhis", "justfantasy")
	scope.SetTag("isthis", "reallife")
	scope.SetLevel(bugtrack.LevelFatal)
	scope.SetUser(bugtrack.User{
		ID: "1337",
	})
	ctx := context.Background()

	func() {
		defer bugtrack.Recover(ctx, nil)
		fooErr()
	}()

	func() {
		defer bugtrack.Recover(ctx, nil)
		fooMsg()
	}()

	flushCtx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	bugtrack.Flush(flushCtx)
	cancel()
}
