package mobility

import (
	"math"
	"testing"
	"time"

	"github.com/shanth1/polygon/core/internal/domain"
)

func TestRandomWalkZeroSpeed(t *testing.T) {
	model := NewRandomWalk(1)
	node := domain.Node{Pos: domain.Vec3{X: 10, Y: 20, Z: 5}, Velocity: domain.Vec3{X: 1, Z: 2}}
	result := model.Step(node, domain.World{Width: 100, Height: 100}, domain.SimulationParams{Speed: 0, Chaos: 1}, time.Second)
	if result.Pos != (domain.Vec3{X: 10, Y: 20}) || result.Velocity != (domain.Vec3{}) {
		t.Fatalf("unexpected node: %+v", result)
	}
}

func TestRandomWalkKeepsDirectionWithoutChaos(t *testing.T) {
	model := NewRandomWalk(2)
	world := domain.World{Width: 1000, Height: 1000}
	params := domain.SimulationParams{Speed: 5, Chaos: 0}
	first := model.Step(domain.Node{Pos: domain.Vec3{X: 500, Y: 500}}, world, params, time.Second)
	second := model.Step(first, world, params, time.Second)
	if math.Abs(second.Pos.X-(first.Pos.X+first.Velocity.X)) > 1e-9 {
		t.Fatalf("unexpected x position: %f", second.Pos.X)
	}
	if math.Abs(second.Pos.Y-(first.Pos.Y+first.Velocity.Y)) > 1e-9 {
		t.Fatalf("unexpected y position: %f", second.Pos.Y)
	}
	if second.Pos.Z != 0 || second.Velocity.Z != 0 {
		t.Fatalf("movement left 2D plane: %+v", second)
	}
}

func TestRandomWalkBouncesAtWorldBounds(t *testing.T) {
	model := NewRandomWalk(3)
	node := domain.Node{Pos: domain.Vec3{X: 9, Y: 5}, Velocity: domain.Vec3{X: 10}}
	result := model.Step(node, domain.World{Width: 10, Height: 10}, domain.SimulationParams{Speed: 10}, time.Second)
	if result.Pos.X != 1 || result.Velocity.X != -10 {
		t.Fatalf("unexpected bounce: %+v", result)
	}
}
