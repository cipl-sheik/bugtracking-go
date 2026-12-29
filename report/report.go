package report

import (
	"encoding/json"
	"time"

	"github.com/cipl-sheik/bugtracking-go/protocol"
)

// ClientReport is the payload sent to BugTrack for tracking discarded events.
type ClientReport struct {
	Timestamp       time.Time        `json:"timestamp"`
	DiscardedEvents []DiscardedEvent `json:"discarded_events"`
}

// ToEnvelopeItem converts the ClientReport to an envelope item.
func (r *ClientReport) ToEnvelopeItem() (*protocol.EnvelopeItem, error) {
	payload, err := json.Marshal(r)
	if err != nil {
		return nil, err
	}
	return protocol.NewClientReportItem(payload), nil
}
