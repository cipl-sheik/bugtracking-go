package bugtrackecho_test

import (
	"context"
	"net/http"

	"github.com/cipl-sheik/bugtracking-go"
	bugtrackecho "github.com/cipl-sheik/bugtracking-go/echo"
	"github.com/labstack/echo/v5"
)

func Example() {
	router := echo.New()
	router.Use(bugtrackecho.New(bugtrackecho.Options{}))
	router.GET("/", func(c *echo.Context) error {
		expensiveThing := func(ctx context.Context) error {
			_, span := bugtrack.StartSpan(ctx, "expensive_thing")
			defer span.Finish()
			// do resource intensive thing
			return nil
		}

		err := expensiveThing(c.Request().Context())
		if err != nil {
			return err
		}

		return c.NoContent(http.StatusOK)
	})
}
