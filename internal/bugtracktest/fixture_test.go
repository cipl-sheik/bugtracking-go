package bugtracktest

import (
	"context"
	"testing"

	"github.com/cipl-sheik/bugtracking-go"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/stretchr/testify/assert"
)

type contextKey struct{}

func TestNewBugTrackFixture_Isolated(t *testing.T) {
	t.Parallel()

	f := NewFixture(t)

	assert.NotNil(t, f.Scope, "scope should not be nil")
	assert.NotNil(t, f.Context, "context should not be nil")
	assert.NotNil(t, f.Client, "client should not be nil")
	assert.NotNil(t, f.Transport, "transport should not be nil")
	assert.NotSame(t, bugtrack.GlobalScope(), f.Scope, "isolated fixture scope should not be the global scope")
}

func TestNewBugTrackFixture_Global(t *testing.T) {
	f := NewFixture(t, WithGlobal())

	bugtrack.CaptureMessage(context.Background(), "global")
	f.Flush()
	f.AssertEventCount(1)
	assert.NotNil(t, f.Client, "client should not be nil")
}

func TestNewBugTrackFixture_WithClientOptions(t *testing.T) {
	t.Parallel()

	f := NewFixture(t,
		WithClientOptions(bugtrack.ClientOptions{
			Environment: "test-env",
		}),
	)

	bugtrack.CaptureMessage(f.Context, "hello")
	f.Flush()

	events := f.Events()
	assert.Len(t, events, 1, "event count")
	assert.Equal(t, "test-env", events[0].Environment, "environment")
}

func TestFixture_NewContext(t *testing.T) {
	t.Parallel()

	f := NewFixture(t)
	parent := context.WithValue(context.Background(), contextKey{}, "value")

	ctx := f.NewContext(parent)

	assert.Equal(t, "value", ctx.Value(contextKey{}), "context value")
	assert.NotNil(t, bugtrack.ScopeFromContext(ctx), "context scope")
	assert.Same(t, f.Client, bugtrack.ClientFromContext(ctx), "context client")
}

func TestNewContext(t *testing.T) {
	t.Parallel()

	parent := context.WithValue(context.Background(), contextKey{}, "value")
	ctx := NewContext(parent, t)

	assert.Equal(t, "value", ctx.Value(contextKey{}), "context value")
	assert.NotNil(t, bugtrack.ScopeFromContext(ctx), "context scope")
}

func TestNewContext_NilParent(t *testing.T) {
	t.Parallel()

	ctx := NewContext(nil, t) //nolint:staticcheck // SA1012: passing nil context for the test

	assert.NotNil(t, bugtrack.ScopeFromContext(ctx), "context scope")
	assert.Nil(t, ctx.Value(contextKey{}), "context value")
}

func TestBugTrackFixture_Events_ExcludesTransactions(t *testing.T) {
	t.Parallel()

	f := NewFixture(t, WithClientOptions(bugtrack.ClientOptions{
		TracesSampleRate: new(1.0),
	}))
	ctx := f.NewContext(t.Context())
	bugtrack.CaptureMessage(ctx, "error event")
	_, span := bugtrack.StartSpan(ctx, "test-tx")
	span.Finish()

	f.Flush()

	events := f.Events()
	assert.Len(t, events, 1, "event count")
	assert.Equal(t, "error event", events[0].Message, "event message")
	assert.Len(t, f.Transactions(), 1, "transaction count")
}

func TestBugTrackFixture_AssertEventCount(t *testing.T) {
	t.Parallel()

	f := NewFixture(t)
	bugtrack.CaptureMessage(f.Context, "one")
	bugtrack.CaptureMessage(f.Context, "two")

	f.AssertEventCount(2)
}

func TestBugTrackFixture_DiffEvents(t *testing.T) {
	t.Parallel()

	f := NewFixture(t)
	bugtrack.CaptureMessage(f.Context, "hello")

	want := []*bugtrack.Event{
		{Message: "hello", Level: bugtrack.LevelInfo},
	}
	if diff := f.DiffEvents(want); diff != "" {
		t.Errorf("DiffEvents mismatch (-want +got):\n%s", diff)
	}
}

func TestBugTrackFixture_DiffEvents_WithExtraOpts(t *testing.T) {
	t.Parallel()

	f := NewFixture(t)
	bugtrack.CaptureMessage(f.Context, "hello")

	want := []*bugtrack.Event{
		{Message: "hello"},
	}
	if diff := f.DiffEvents(want, cmpopts.IgnoreFields(bugtrack.Event{}, "Level")); diff != "" {
		t.Errorf("DiffEvents mismatch (-want +got):\n%s", diff)
	}
}

func TestDefaultEventCmpOpts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		a    *bugtrack.Event
		b    *bugtrack.Event
	}{
		{
			name: "ignores variable event fields",
			a: &bugtrack.Event{
				Message: "same",
				EventID: "aaa",
			},
			b: &bugtrack.Event{
				Message: "same",
				EventID: "bbb",
			},
		},
		{
			name: "ignores request env and equates empty collections",
			a: &bugtrack.Event{
				Message: "same",
				Request: &bugtrack.Request{Env: map[string]string{"A": "1"}},
				Tags:    nil,
			},
			b: &bugtrack.Event{
				Message: "same",
				Request: &bugtrack.Request{},
				Tags:    map[string]string{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if diff := cmp.Diff(tt.a, tt.b, DefaultEventCmpOpts...); diff != "" {
				t.Errorf("DefaultEventCmpOpts mismatch (-a +b):\n%s", diff)
			}
		})
	}
}
