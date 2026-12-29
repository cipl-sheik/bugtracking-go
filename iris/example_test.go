package bugtrackiris_test

import (
	"context"
	"net/http"

	"github.com/cipl-sheik/bugtracking-go"
	bugtrackiris "github.com/cipl-sheik/bugtracking-go/iris"
	"github.com/kataras/iris/v12"
)

func Example() {
	app := iris.New()
	app.Use(bugtrackiris.New(bugtrackiris.Options{}))
	app.Get("/", func(ctx iris.Context) {
		expensiveThing := func(ctx context.Context) {
			_, span := bugtrack.StartSpan(ctx, "expensive_thing")
			defer span.Finish()
			// do resource intensive thing
		}

		expensiveThing(ctx.Request().Context())

		ctx.StatusCode(http.StatusOK)
	})
}
