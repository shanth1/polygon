package app

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"

	"github.com/shanth1/polygon/core/internal/adapters/mobility"
	"github.com/shanth1/polygon/core/internal/adapters/propagation"
	"github.com/shanth1/polygon/core/internal/domain"
)

type operationRecorder struct {
	mu         sync.Mutex
	operations []string
}

func (r *operationRecorder) add(operation string) {
	r.mu.Lock()
	r.operations = append(r.operations, operation)
	r.mu.Unlock()
}

func (r *operationRecorder) snapshot() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.operations...)
}

func (r *operationRecorder) reset() {
	r.mu.Lock()
	r.operations = nil
	r.mu.Unlock()
}

type lifecycleRuntime struct {
	recorder *operationRecorder
}

func (r *lifecycleRuntime) Start(ctx context.Context, nodes []domain.Node, subnet string) error {
	r.recorder.add("start")
	return nil
}

func (r *lifecycleRuntime) Stop(ctx context.Context) error {
	r.recorder.add("stop")
	return nil
}

func (r *lifecycleRuntime) Ping(ctx context.Context, request domain.PingRequest) (<-chan domain.PingResult, error) {
	results := make(chan domain.PingResult)
	close(results)
	return results, nil
}

func (r *lifecycleRuntime) Logs(nodeID domain.NodeID) ([]domain.LogLine, error) {
	return nil, nil
}

type lifecycleMedium struct {
	recorder *operationRecorder
	failNode domain.NodeID
}

func (m *lifecycleMedium) Attach(ctx context.Context, node domain.Node) error {
	m.recorder.add("attach:" + string(node.ID))
	if node.ID == m.failNode {
		return errors.New("attach failed")
	}
	return nil
}

func (m *lifecycleMedium) Detach(ctx context.Context, nodeID domain.NodeID) error {
	m.recorder.add("detach:" + string(nodeID))
	return nil
}

func (m *lifecycleMedium) Read(ctx context.Context, nodeID domain.NodeID) (domain.Frame, error) {
	<-ctx.Done()
	return domain.Frame{}, ctx.Err()
}

func (m *lifecycleMedium) Write(ctx context.Context, nodeID domain.NodeID, frame domain.Frame) error {
	return nil
}

func TestSimulationServiceMediumLifecycle(t *testing.T) {
	recorder := &operationRecorder{}
	service, err := NewSimulationService(
		testScenario(),
		&lifecycleRuntime{recorder: recorder},
		&lifecycleMedium{recorder: recorder},
		mobility.NewRandomWalk(1),
		propagation.NewDistance(),
		newRecordingSink(),
		2,
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Bootstrap(context.Background()); err != nil {
		t.Fatal(err)
	}
	assertLifecycleOperations(t, recorder.snapshot(), []string{"start"}, "attach", false)

	recorder.reset()
	if err := service.Reset(context.Background()); err != nil {
		t.Fatal(err)
	}
	operations := recorder.snapshot()
	if len(operations) != 12 || operations[5] != "stop" || operations[6] != "start" {
		t.Fatalf("unexpected reset operations: %v", operations)
	}
	assertNodeOperations(t, operations[:5], "detach")
	assertNodeOperations(t, operations[7:], "attach")

	recorder.reset()
	if err := service.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	assertLifecycleOperations(t, recorder.snapshot(), nil, "detach", true)
	if err := service.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if operations := recorder.snapshot(); len(operations) != 6 {
		t.Fatalf("close was not idempotent: %v", operations)
	}
}

func TestSimulationServiceAttachRollback(t *testing.T) {
	recorder := &operationRecorder{}
	service, err := NewSimulationService(
		testScenario(),
		&lifecycleRuntime{recorder: recorder},
		&lifecycleMedium{recorder: recorder, failNode: "node-3"},
		mobility.NewRandomWalk(1),
		propagation.NewDistance(),
		newRecordingSink(),
		2,
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Bootstrap(context.Background()); err == nil {
		t.Fatal("expected attach failure")
	}
	expected := []string{
		"start",
		"attach:node-1",
		"attach:node-2",
		"attach:node-3",
		"detach:node-1",
		"detach:node-2",
		"stop",
	}
	if operations := recorder.snapshot(); !reflect.DeepEqual(operations, expected) {
		t.Fatalf("unexpected rollback operations: %v", operations)
	}
	if err := service.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func assertLifecycleOperations(t *testing.T, operations, prefix []string, operation string, stopped bool) {
	t.Helper()
	expectedLength := len(prefix) + 5
	if stopped {
		expectedLength++
	}
	if len(operations) != expectedLength {
		t.Fatalf("unexpected operations: %v", operations)
	}
	if len(prefix) > 0 && !reflect.DeepEqual(operations[:len(prefix)], prefix) {
		t.Fatalf("unexpected operation prefix: %v", operations)
	}
	assertNodeOperations(t, operations[len(prefix):len(prefix)+5], operation)
	if stopped && operations[len(operations)-1] != "stop" {
		t.Fatalf("runtime was not stopped last: %v", operations)
	}
}

func assertNodeOperations(t *testing.T, operations []string, operation string) {
	t.Helper()
	if len(operations) != 5 {
		t.Fatalf("unexpected node operations: %v", operations)
	}
	for i, current := range operations {
		expected := fmt.Sprintf("%s:node-%d", operation, i+1)
		if current != expected {
			t.Fatalf("unexpected node operations: %v", operations)
		}
	}
}
