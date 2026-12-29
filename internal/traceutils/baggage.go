package traceutils

import (
	"fmt"
	"strings"

	"github.com/cipl-sheik/bugtracking-go/internal/debuglog"
	"github.com/cipl-sheik/bugtracking-go/internal/otel/baggage"
)

// MergeBaggage merges an existing baggage header with a BugTrack-generated one.
//
// Existing third-party members are preserved while stale BugTrack members are
// replaced by the generated baggage. The helper is best-effort and only keeps
// the BugTrack baggage in case the existing one is malformed.
func MergeBaggage(existingHeader, bugtrackHeader string) (string, error) {
	// TODO: we are reparsing the headers here, because we currently don't
	// expose a method to get only DSC or its baggage members.
	bugtrackBaggage, err := baggage.Parse(bugtrackHeader)
	if err != nil {
		return "", fmt.Errorf("cannot parse bugtrackHeader: %w", err)
	}

	existingBaggage, err := baggage.Parse(existingHeader)
	if err != nil {
		if bugtrackBaggage.Len() == 0 {
			return "", fmt.Errorf("cannot parse existingHeader: %w", err)
		}
		// in case that the incoming header is malformed we should only
		// care about merging bugtrack related baggage information for distributed tracing.
		debuglog.Printf("malformed incoming header: %v", err)
		return bugtrackBaggage.String(), nil
	}

	parts := make([]string, 0, bugtrackBaggage.Len()+existingBaggage.Len())
	if s := bugtrackBaggage.String(); s != "" {
		parts = append(parts, s)
	}
	for _, member := range existingBaggage.Members() {
		if strings.HasPrefix(member.Key(), "bugtrack-") {
			continue
		}
		parts = append(parts, member.String())
	}

	return strings.Join(parts, ","), nil
}
