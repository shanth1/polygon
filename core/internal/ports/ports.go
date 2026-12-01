package ports

import (
	"context"
	"time"

	"github.com/shanth1/polygon/core/internal/domain"
)

type NodeRuntime interface {
	Start(ctx context.Context, nodes []domain.Node, subnet string) error
	Stop(ctx context.Context) error
	Ping(ctx context.Context, request domain.PingRequest) (<-chan domain.PingResult, error)
	Logs(nodeID domain.NodeID) ([]domain.LogLine, error)
}

type MediumAdapter interface {
	Attach(ctx context.Context, node domain.Node) error
	Detach(ctx context.Context, nodeID domain.NodeID) error
	Read(ctx context.Context, nodeID domain.NodeID) (domain.Frame, error)
	Write(ctx context.Context, nodeID domain.NodeID, frame domain.Frame) error
}

type MobilityModel interface {
	Step(node domain.Node, world domain.World, params domain.SimulationParams, delta time.Duration) domain.Node
}

type PropagationModel interface {
	Evaluate(from, to domain.Node, params domain.SimulationParams) domain.LinkState
}

type EventSink interface {
	Publish(event domain.Event)
}
