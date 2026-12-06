package httpws

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/shanth1/polygon/core/internal/domain"
)

func TestPublishCoalescesSnapshotsWithoutDroppingEvents(t *testing.T) {
	hub := NewHub()
	ctx, cancel := context.WithCancel(hub.ctx)
	defer cancel()
	subscriber := &client{
		events:    make(chan []byte, clientEventBufferSize),
		snapshots: make(chan []byte, 1),
		ctx:       ctx,
		cancel:    cancel,
	}
	hub.clients[subscriber] = struct{}{}
	defer func() {
		hub.mu.Lock()
		delete(hub.clients, subscriber)
		hub.mu.Unlock()
		hub.Close()
	}()

	hub.Publish(domain.Event{Type: domain.EventSnapshot, Timestamp: 1, Payload: domain.State{}})
	hub.Publish(domain.Event{Type: domain.EventSnapshot, Timestamp: 2, Payload: domain.State{}})
	hub.Publish(domain.Event{
		Type:      domain.EventLog,
		Timestamp: 3,
		Payload:   domain.LogEvent{NodeID: "node-1", Kind: domain.LogKindOutput, Stream: "stdout", Line: "diagnostic"},
	})

	first := <-subscriber.snapshots
	var envelope envelopeDTO
	if err := json.Unmarshal(first, &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Timestamp != 2 {
		t.Fatalf("got snapshot timestamp %d", envelope.Timestamp)
	}
	select {
	case extra := <-subscriber.snapshots:
		t.Fatalf("snapshot was not coalesced: %s", extra)
	default:
	}
	select {
	case data := <-subscriber.events:
		if len(data) == 0 {
			t.Fatal("empty diagnostic event")
		}
	default:
		t.Fatal("diagnostic event was dropped")
	}
}
