package propagation

import (
	"testing"

	"github.com/shanth1/polygon/core/internal/domain"
)

func TestDistanceEvaluate(t *testing.T) {
	model := NewDistance()
	params := domain.SimulationParams{Range: 100, DelayMs: 20, DropRate: 0.05, BandwidthKbps: 1000}
	from := domain.Node{ID: "node-1"}
	to := domain.Node{ID: "node-2", Pos: domain.Vec3{X: 30, Y: 40}}
	link := model.Evaluate(from, to, params)
	if !link.Reachable || link.Distance != 50 || link.SpeedKbps != 500 || link.DelayMs != 30 || link.Loss != 0.05 {
		t.Fatalf("unexpected link: %+v", link)
	}
}

func TestDistanceEvaluateUnreachable(t *testing.T) {
	model := NewDistance()
	params := domain.SimulationParams{Range: 100, DelayMs: 20, DropRate: 0.05, BandwidthKbps: 1000}
	link := model.Evaluate(domain.Node{ID: "node-1"}, domain.Node{ID: "node-2", Pos: domain.Vec3{X: 101}}, params)
	if link.Reachable || link.SpeedKbps != 0 || link.DelayMs != 20 {
		t.Fatalf("unexpected link: %+v", link)
	}
}

func TestDistanceEvaluateRangeEdge(t *testing.T) {
	model := NewDistance()
	params := domain.SimulationParams{Range: 100, DelayMs: 20, BandwidthKbps: 1000}
	link := model.Evaluate(domain.Node{}, domain.Node{Pos: domain.Vec3{X: 100}}, params)
	if !link.Reachable || link.SpeedKbps != 1 || link.DelayMs != 40 {
		t.Fatalf("unexpected link: %+v", link)
	}
}
