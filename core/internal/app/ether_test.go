package app

import (
	"context"
	"errors"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/shanth1/polygon/core/internal/domain"
)

type staticTopology struct {
	state domain.State
}

func (t staticTopology) State() domain.State {
	return t.state
}

type mediumWrite struct {
	target domain.NodeID
	frame  domain.Frame
}

type fakeMedium struct {
	mu     sync.Mutex
	writes []mediumWrite
}

func (m *fakeMedium) Attach(ctx context.Context, node domain.Node) error {
	return nil
}

func (m *fakeMedium) Detach(ctx context.Context, nodeID domain.NodeID) error {
	return nil
}

func (m *fakeMedium) Read(ctx context.Context, nodeID domain.NodeID) (domain.Frame, error) {
	<-ctx.Done()
	return domain.Frame{}, ctx.Err()
}

func (m *fakeMedium) Write(ctx context.Context, nodeID domain.NodeID, frame domain.Frame) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.writes = append(m.writes, mediumWrite{target: nodeID, frame: frame})
	return nil
}

func TestEtherUnicast(t *testing.T) {
	medium := &fakeMedium{}
	sink := newRecordingSink()
	ether := NewEther(context.Background(), medium, staticTopology{state: etherState(0)}, sink, 1)
	frame := ethernetFrame(t, "02:00:00:00:00:02")
	if err := ether.Forward(context.Background(), frame); err != nil {
		t.Fatal(err)
	}
	if len(medium.writes) != 1 || medium.writes[0].target != "node-2" {
		t.Fatalf("unexpected writes: %+v", medium.writes)
	}
	event := <-sink.notify
	packet := event.Payload.(domain.PacketEvent)
	if !packet.Delivered || packet.Protocol != "icmp" || packet.SizeBytes != len(frame.Payload) {
		t.Fatalf("unexpected packet: %+v", packet)
	}
}

func TestEtherDropsFrame(t *testing.T) {
	medium := &fakeMedium{}
	sink := newRecordingSink()
	state := etherState(1)
	ether := NewEther(context.Background(), medium, staticTopology{state: state}, sink, 1)
	if err := ether.Forward(context.Background(), ethernetFrame(t, "02:00:00:00:00:02")); err != nil {
		t.Fatal(err)
	}
	if len(medium.writes) != 0 {
		t.Fatalf("unexpected writes: %+v", medium.writes)
	}
	event := <-sink.notify
	if event.Payload.(domain.PacketEvent).Delivered {
		t.Fatal("dropped packet was reported as delivered")
	}
}

func TestEtherBroadcastOnlyUsesReachableLinks(t *testing.T) {
	medium := &fakeMedium{}
	sink := newRecordingSink()
	ether := NewEther(context.Background(), medium, staticTopology{state: etherState(0)}, sink, 1)
	if err := ether.Forward(context.Background(), ethernetFrame(t, "ff:ff:ff:ff:ff:ff")); err != nil {
		t.Fatal(err)
	}
	if len(medium.writes) != 1 || medium.writes[0].target != "node-2" {
		t.Fatalf("unexpected writes: %+v", medium.writes)
	}
	if event := <-sink.notify; event.Payload.(domain.PacketEvent).To != "node-2" {
		t.Fatalf("unexpected event: %+v", event)
	}
}

func TestEtherRejectsUnknownDestination(t *testing.T) {
	ether := NewEther(context.Background(), &fakeMedium{}, staticTopology{state: etherState(0)}, newRecordingSink(), 1)
	if err := ether.Forward(context.Background(), ethernetFrame(t, "02:00:00:00:00:ff")); err == nil {
		t.Fatal("expected unknown destination error")
	}
}

type blockingMedium struct {
	closed chan struct{}
	once   sync.Once
}

func (m *blockingMedium) Attach(ctx context.Context, node domain.Node) error {
	return nil
}

func (m *blockingMedium) Detach(ctx context.Context, nodeID domain.NodeID) error {
	m.once.Do(func() {
		close(m.closed)
	})
	return nil
}

func (m *blockingMedium) Read(ctx context.Context, nodeID domain.NodeID) (domain.Frame, error) {
	<-m.closed
	return domain.Frame{}, errors.New("medium is closed")
}

func (m *blockingMedium) Write(ctx context.Context, nodeID domain.NodeID, frame domain.Frame) error {
	return nil
}

func TestEtherCloseReleasesBlockedRead(t *testing.T) {
	medium := &blockingMedium{closed: make(chan struct{})}
	ether := NewEther(context.Background(), medium, staticTopology{state: etherState(0)}, newRecordingSink(), 1)
	if err := ether.Attach(context.Background(), domain.Node{ID: "node-1"}); err != nil {
		t.Fatal(err)
	}
	closed := make(chan error, 1)
	go func() {
		closed <- ether.Close(context.Background())
	}()
	select {
	case err := <-closed:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("close did not release the blocked read")
	}
}

func etherState(loss float64) domain.State {
	nodes := []domain.Node{
		{ID: "node-1", MAC: "02:00:00:00:00:01"},
		{ID: "node-2", MAC: "02:00:00:00:00:02"},
		{ID: "node-3", MAC: "02:00:00:00:00:03"},
	}
	return domain.State{
		Nodes: nodes,
		Links: []domain.LinkState{
			{From: "node-1", To: "node-2", Reachable: true, Loss: loss},
			{From: "node-1", To: "node-3", Reachable: false, Loss: loss},
		},
	}
}

func ethernetFrame(t *testing.T, destination string) domain.Frame {
	t.Helper()
	mac, err := net.ParseMAC(destination)
	if err != nil {
		t.Fatal(err)
	}
	payload := make([]byte, 64)
	copy(payload[:6], mac)
	payload[12] = 0x08
	payload[13] = 0x00
	payload[23] = 1
	return domain.Frame{SenderID: "node-1", MediumType: domain.MediumEthernet, Payload: payload}
}
