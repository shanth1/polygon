package app

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/shanth1/polygon/core/internal/adapters/mobility"
	"github.com/shanth1/polygon/core/internal/adapters/propagation"
	"github.com/shanth1/polygon/core/internal/domain"
)

type recordingSink struct {
	mu     sync.Mutex
	events []domain.Event
	notify chan domain.Event
}

func newRecordingSink() *recordingSink {
	return &recordingSink{notify: make(chan domain.Event, 64)}
}

func (s *recordingSink) Publish(event domain.Event) {
	s.mu.Lock()
	s.events = append(s.events, event)
	s.mu.Unlock()
	s.notify <- event
}

type fakeRuntime struct {
	mu    sync.Mutex
	nodes []domain.Node
}

func (r *fakeRuntime) Start(ctx context.Context, nodes []domain.Node, subnet string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nodes = append([]domain.Node(nil), nodes...)
	return nil
}

func (r *fakeRuntime) Stop(ctx context.Context) error {
	return nil
}

func (r *fakeRuntime) Ping(ctx context.Context, request domain.PingRequest) (<-chan domain.PingResult, error) {
	results := make(chan domain.PingResult, request.Count)
	for i := 0; i < request.Count; i++ {
		results <- domain.PingResult{Sequence: i, Delivered: request.Link.Reachable, DelayMs: request.Link.DelayMs}
	}
	close(results)
	return results, nil
}

func (r *fakeRuntime) Logs(nodeID domain.NodeID) ([]domain.LogLine, error) {
	return []domain.LogLine{}, nil
}

func TestSimulationServiceLifecycle(t *testing.T) {
	sink := newRecordingSink()
	service, err := NewSimulationService(testScenario(), &fakeRuntime{}, nil, mobility.NewRandomWalk(1), propagation.NewDistance(), sink, 2)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Bootstrap(context.Background()); err != nil {
		t.Fatal(err)
	}
	state := service.State()
	if state.Status != domain.SimulationPaused || len(state.Nodes) != 5 || len(state.Links) != 20 {
		t.Fatalf("unexpected initial state: %+v", state)
	}
	if state.Nodes[0].IP != "10.10.0.1" || state.Nodes[4].IP != "10.10.0.5" {
		t.Fatalf("unexpected addresses: %+v", state.Nodes)
	}

	service.Start()
	service.Step(time.Second)
	moved := service.State()
	if reflect.DeepEqual(moved.Nodes, state.Nodes) {
		t.Fatal("nodes did not move")
	}
	service.Pause()
	paused := service.State()
	service.Step(time.Second)
	if !reflect.DeepEqual(service.State().Nodes, paused.Nodes) {
		t.Fatal("nodes moved while paused")
	}

	speed := 12.0
	params, err := service.UpdateParams(ParamsUpdate{Speed: &speed})
	if err != nil {
		t.Fatal(err)
	}
	if params.Speed != 12 || params.Chaos != testScenario().Mobility.Chaos {
		t.Fatalf("unexpected params: %+v", params)
	}
	invalidRange := 0.0
	if _, err := service.UpdateParams(ParamsUpdate{Range: &invalidRange}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := service.Reset(context.Background()); err != nil {
		t.Fatal(err)
	}
	reset := service.State()
	if reset.Status != domain.SimulationPaused || !reflect.DeepEqual(reset.Nodes, state.Nodes) {
		t.Fatalf("unexpected reset state: %+v", reset)
	}
}

func TestSimulationServiceStationaryStepDoesNotPublishSnapshots(t *testing.T) {
	sink := newRecordingSink()
	scenario := testScenario()
	scenario.Mobility.Speed = 0
	service, err := NewSimulationService(scenario, &fakeRuntime{}, nil, mobility.NewRandomWalk(1), propagation.NewDistance(), sink, 2)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Bootstrap(context.Background()); err != nil {
		t.Fatal(err)
	}
	initial := service.State()
	service.Start()
	sink.mu.Lock()
	eventCount := len(sink.events)
	sink.mu.Unlock()
	service.Step(time.Second)
	if !reflect.DeepEqual(service.State().Nodes, initial.Nodes) {
		t.Fatal("stationary nodes moved")
	}
	sink.mu.Lock()
	defer sink.mu.Unlock()
	if len(sink.events) != eventCount {
		t.Fatal("stationary step published redundant telemetry")
	}
}

func TestSimulationServicePingPublishesPackets(t *testing.T) {
	sink := newRecordingSink()
	service, err := NewSimulationService(testScenario(), &fakeRuntime{}, nil, mobility.NewRandomWalk(1), propagation.NewDistance(), sink, 2)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Bootstrap(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := service.Ping("node-1", "10.10.0.2", 2); err != nil {
		t.Fatal(err)
	}
	packets := 0
	for packets < 2 {
		select {
		case event := <-sink.notify:
			if event.Type == domain.EventPacket {
				payload := event.Payload.(domain.PacketEvent)
				if payload.From != "node-1" || payload.To != "node-2" || payload.Protocol != "icmp" {
					t.Fatalf("unexpected packet: %+v", payload)
				}
				packets++
			}
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for packets")
		}
	}
}

func testScenario() domain.Scenario {
	return domain.Scenario{
		Name:  "test",
		World: domain.WorldConfig{Width: 200, Height: 200, TickMs: 50},
		Network: domain.NetworkConfig{
			Subnet:        "10.10.0.0/24",
			Range:         75,
			DelayMs:       0,
			DropRate:      0,
			BandwidthKbps: 1000,
		},
		Mobility: domain.MobilityConfig{Mode: "random_walk", Chaos: 0.4, Speed: 6},
		Nodes:    domain.NodesConfig{Count: 5, Image: "test:latest"},
	}
}
