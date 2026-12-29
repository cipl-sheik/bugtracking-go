package bugtrack_test

import (
	"context"
	"fmt"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/cipl-sheik/bugtracking-go"
	"github.com/cipl-sheik/bugtracking-go/attribute"
	"github.com/cipl-sheik/bugtracking-go/internal/bugtracktest"
	"github.com/stretchr/testify/require"
)

func TestConcurrentSharedIsolation(t *testing.T) {
	t.Parallel()
	f := bugtracktest.NewFixture(t)
	ctx, scope := bugtrack.WithScope(bugtrack.ContextWithClient(context.Background(), f.Client))
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func(x int) {
			defer wg.Done()
			touchScope(ctx, scope, x)
			scope.Clear()
			scope.Clone()
		}(i)
	}
	wg.Wait()
	f.Flush()
	require.Len(t, f.Events(), 20)
}

func touchScope(ctx context.Context, scope *bugtrack.Scope, x int) {
	scope.SetTag("foo", "bar")
	scope.SetContext("foo", bugtrack.Context{"foo": "bar"})
	scope.SetAttributes(attribute.String("foo", "bar"))
	scope.RemoveAttribute("foo")
	scope.SetLevel(bugtrack.LevelDebug)
	scope.SetFingerprint([]string{"foo"})
	bugtrack.AddBreadcrumb(bugtrack.ContextWithScope(ctx, scope), &bugtrack.Breadcrumb{Message: "foo"})
	scope.AddAttachment(&bugtrack.Attachment{Filename: "foo.txt"})
	scope.SetUser(bugtrack.User{ID: "foo"})
	scope.SetRequest(httptest.NewRequest("GET", "/foo", nil))
	scope.SetPropagationContext(bugtrack.NewPropagationContext())

	bugtrack.CaptureError(ctx, fmt.Errorf("error %d", x))

	scope.ClearBreadcrumbs()
	scope.Clone()
}
