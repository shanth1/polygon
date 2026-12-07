package mock

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/shanth1/polygon/core/internal/domain"
)

type eventSink struct {
	mu     sync.Mutex
	events []domain.Event
}

func (s *eventSink) Publish(event domain.Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, event)
}

func TestRuntimePingAndLogs(t *testing.T) {
	sink := &eventSink{}
	runtime := NewRuntime(sink, 1)
	nodes := []domain.Node{{ID: "node-1", IP: "10.10.0.1"}, {ID: "node-2", IP: "10.10.0.2"}}
	if err := runtime.Start(context.Background(), nodes, "10.10.0.0/24"); err != nil {
		t.Fatal(err)
	}
	results, err := runtime.Ping(context.Background(), domain.PingRequest{
		SourceID: "node-1",
		TargetID: "node-2",
		TargetIP: "10.10.0.2",
		Count:    2,
		Range:    75,
		Link:     domain.LinkState{Reachable: true, Distance: 40},
	})
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for result := range results {
		if !result.Delivered {
			t.Fatalf("unexpected result: %+v", result)
		}
		count++
	}
	if count != 2 {
		t.Fatalf("got %d results", count)
	}
	lines, err := runtime.Logs("node-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 3 {
		t.Fatalf("got %d log lines: %+v", len(lines), lines)
	}
	if lines[0].Kind != domain.LogKindResult || lines[2].Kind != domain.LogKindSummary || !strings.Contains(lines[0].Line, "node-1->node-2 (10.10.0.2) seq=1/2") || !strings.Contains(lines[2].Line, "delivered=2 dropped=0 unreachable=0") {
		t.Fatalf("unclear successful ping logs: %+v", lines)
	}
	sink.mu.Lock()
	defer sink.mu.Unlock()
	if len(sink.events) != 3 {
		t.Fatalf("got %d events", len(sink.events))
	}
}

func TestRuntimePingUnreachable(t *testing.T) {
	runtime := NewRuntime(&eventSink{}, 1)
	if err := runtime.Start(context.Background(), []domain.Node{{ID: "node-1"}}, "10.10.0.0/24"); err != nil {
		t.Fatal(err)
	}
	results, err := runtime.Ping(context.Background(), domain.PingRequest{SourceID: "node-1", TargetIP: "10.10.0.2", Count: 1})
	if err != nil {
		t.Fatal(err)
	}
	result := <-results
	if result.Delivered {
		t.Fatal("unreachable ping was delivered")
	}
}

func TestRuntimePingFailureLogs(t *testing.T) {
	tests := []struct {
		name     string
		link     domain.LinkState
		expected string
	}{
		{name: "packet loss", link: domain.LinkState{Reachable: true, Distance: 40, Loss: 1}, expected: "dropped by packet loss"},
		{name: "out of range", link: domain.LinkState{Distance: 90}, expected: "distance=90.0u exceeds range=75.0u"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			runtime := NewRuntime(&eventSink{}, 1)
			nodes := []domain.Node{{ID: "node-1", IP: "10.10.0.1"}, {ID: "node-2", IP: "10.10.0.2"}}
			if err := runtime.Start(context.Background(), nodes, "10.10.0.0/24"); err != nil {
				t.Fatal(err)
			}
			results, err := runtime.Ping(context.Background(), domain.PingRequest{
				SourceID: "node-1",
				TargetID: "node-2",
				TargetIP: "10.10.0.2",
				Count:    1,
				Range:    75,
				Link:     test.link,
			})
			if err != nil {
				t.Fatal(err)
			}
			if result := <-results; result.Delivered {
				t.Fatal("failed ping was delivered")
			}
			for range results {
			}
			lines, err := runtime.Logs("node-1")
			if err != nil {
				t.Fatal(err)
			}
			if len(lines) != 2 || !strings.Contains(lines[0].Line, test.expected) || !strings.Contains(lines[1].Line, "complete: sent=1 delivered=0") {
				t.Fatalf("unclear failed ping logs: %+v", lines)
			}
		})
	}
}

func TestRuntimeStopCancelsPing(t *testing.T) {
	runtime := NewRuntime(&eventSink{}, 1)
	if err := runtime.Start(context.Background(), []domain.Node{{ID: "node-1"}}, "10.10.0.0/24"); err != nil {
		t.Fatal(err)
	}
	_, err := runtime.Ping(context.Background(), domain.PingRequest{
		SourceID: "node-1",
		Count:    1,
		Link:     domain.LinkState{Reachable: true, DelayMs: 5000},
	})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		_ = runtime.Stop(context.Background())
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("stop did not cancel ping")
	}
}
