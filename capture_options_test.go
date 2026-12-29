package bugtrack_test

import (
	"testing"

	"github.com/cipl-sheik/bugtracking-go"
	"github.com/cipl-sheik/bugtracking-go/internal/bugtracktest"
	"github.com/stretchr/testify/require"
)

func TestAddBreadcrumbHint(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name    string
		options []bugtrack.BreadcrumbOption
		drop    bool
		write   bool
		want    bugtrack.BreadcrumbHint
	}{
		{name: "supplied", options: []bugtrack.BreadcrumbOption{bugtrack.WithBreadcrumbHint(bugtrack.BreadcrumbHint{"source": "user"}), nil}, want: bugtrack.BreadcrumbHint{"source": "user"}},
		{name: "default", write: true, want: bugtrack.BreadcrumbHint{"callback": "wrote"}},
		{name: "nil hint", options: []bugtrack.BreadcrumbOption{bugtrack.WithBreadcrumbHint(nil)}, write: true, want: bugtrack.BreadcrumbHint{"callback": "wrote"}},
		{name: "dropped", options: []bugtrack.BreadcrumbOption{bugtrack.WithBreadcrumbHint(bugtrack.BreadcrumbHint{"source": "user"})}, drop: true, want: bugtrack.BreadcrumbHint{"source": "user"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			var gotHint bugtrack.BreadcrumbHint
			fixture := bugtracktest.NewFixture(t, bugtracktest.WithClientOptions(bugtrack.ClientOptions{
				BeforeBreadcrumb: func(breadcrumb *bugtrack.Breadcrumb, hint bugtrack.BreadcrumbHint) *bugtrack.Breadcrumb {
					require.NotNil(t, hint)
					if test.write {
						hint["callback"] = "wrote"
					}
					gotHint = hint
					if test.drop {
						return nil
					}
					return breadcrumb
				},
			}))
			bugtrack.AddBreadcrumb(fixture.Context, &bugtrack.Breadcrumb{Message: "crumb"}, test.options...)
			require.NotEmpty(t, bugtrack.CaptureMessage(fixture.Context, "event"))
			fixture.Flush()
			require.Equal(t, test.want, gotHint)
			events := fixture.Events()
			require.Len(t, events, 1)
			if test.drop {
				require.Empty(t, events[0].Breadcrumbs)
			} else {
				require.Len(t, events[0].Breadcrumbs, 1)
			}
		})
	}
}
