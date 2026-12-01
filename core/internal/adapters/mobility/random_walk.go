package mobility

import (
	"math"
	"math/rand"
	"sync"
	"time"

	"github.com/shanth1/polygon/core/internal/domain"
)

type RandomWalk struct {
	mu  sync.Mutex
	rng *rand.Rand
}

func NewRandomWalk(seed int64) *RandomWalk {
	return &RandomWalk{rng: rand.New(rand.NewSource(seed))}
}

func (m *RandomWalk) Step(node domain.Node, world domain.World, params domain.SimulationParams, delta time.Duration) domain.Node {
	m.mu.Lock()
	defer m.mu.Unlock()

	node.Pos.Z = 0
	node.Velocity.Z = 0
	if params.Speed == 0 {
		node.Velocity = domain.Vec3{}
		return node
	}

	angle := math.Atan2(node.Velocity.Y, node.Velocity.X)
	if node.Velocity.X == 0 && node.Velocity.Y == 0 {
		angle = m.rng.Float64() * 2 * math.Pi
	} else {
		angle += (m.rng.Float64()*2 - 1) * math.Pi * params.Chaos
	}

	node.Velocity.X = math.Cos(angle) * params.Speed
	node.Velocity.Y = math.Sin(angle) * params.Speed
	seconds := delta.Seconds()
	node.Pos.X += node.Velocity.X * seconds
	node.Pos.Y += node.Velocity.Y * seconds
	node.Pos.X, node.Velocity.X = bounce(node.Pos.X, node.Velocity.X, world.Width)
	node.Pos.Y, node.Velocity.Y = bounce(node.Pos.Y, node.Velocity.Y, world.Height)
	return node
}

func bounce(position, velocity, limit float64) (float64, float64) {
	for position < 0 || position > limit {
		if position < 0 {
			position = -position
			velocity = -velocity
		}
		if position > limit {
			position = 2*limit - position
			velocity = -velocity
		}
	}
	return position, velocity
}
