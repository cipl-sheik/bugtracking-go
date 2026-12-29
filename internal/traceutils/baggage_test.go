package traceutils

import (
	"testing"

	"github.com/cipl-sheik/bugtracking-go/internal/testutils"
)

func TestMergeBaggage(t *testing.T) {
	t.Run("both empty", func(t *testing.T) {
		got, err := MergeBaggage("", "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "" {
			t.Fatalf("expected empty baggage, got %q", got)
		}
	})

	t.Run("empty existing returns bugtrack baggage", func(t *testing.T) {
		got, err := MergeBaggage("", "bugtrack-trace_id=123,bugtrack-sampled=true")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		testutils.AssertBaggageStringsEqual(t, got, "bugtrack-trace_id=123,bugtrack-sampled=true")
	})

	t.Run("empty bugtrack returns existing baggage", func(t *testing.T) {
		got, err := MergeBaggage("othervendor=bla", "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		testutils.AssertBaggageStringsEqual(t, got, "othervendor=bla")
	})

	t.Run("preserves third party members", func(t *testing.T) {
		got, err := MergeBaggage("othervendor=bla", "bugtrack-trace_id=123,bugtrack-sampled=true")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		testutils.AssertBaggageStringsEqual(t, got, "othervendor=bla,bugtrack-trace_id=123,bugtrack-sampled=true")
	})

	t.Run("bugtrack members override existing members", func(t *testing.T) {
		got, err := MergeBaggage(
			"othervendor=bla,bugtrack-trace_id=old,bugtrack-sampled=false",
			"bugtrack-trace_id=new,bugtrack-sampled=true",
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		testutils.AssertBaggageStringsEqual(t, got, "othervendor=bla,bugtrack-trace_id=new,bugtrack-sampled=true")
	})

	t.Run("empty generated baggage removes stale BugTrack members", func(t *testing.T) {
		got, err := MergeBaggage("othervendor=bla,bugtrack-trace_id=old,bugtrack-sampled=false", "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		testutils.AssertBaggageStringsEqual(t, got, "othervendor=bla")
	})

	t.Run("invalid existing returns bugtrack baggage", func(t *testing.T) {
		got, err := MergeBaggage("not-valid", "bugtrack-trace_id=123,bugtrack-sampled=true")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		testutils.AssertBaggageStringsEqual(t, got, "bugtrack-trace_id=123,bugtrack-sampled=true")
	})

	t.Run("invalid bugtrack returns empty and error", func(t *testing.T) {
		got, err := MergeBaggage("othervendor=bla", "bugtrack-trace_id=123,invalid member,bugtrack-sampled=true")
		if err == nil {
			t.Fatal("expected error")
		}
		if got != "" {
			t.Fatalf("expected empty baggage, got %q", got)
		}
	})

	t.Run("invalid existing with empty bugtrack still errors", func(t *testing.T) {
		got, err := MergeBaggage("not-valid", "")
		if err == nil {
			t.Fatal("expected error")
		}
		if got != "" {
			t.Fatalf("expected empty baggage, got %q", got)
		}
	})
}
