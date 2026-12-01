package domain

import "math"

type Vec3 struct {
	X float64
	Y float64
	Z float64
}

func (v Vec3) Distance(other Vec3) float64 {
	x := v.X - other.X
	y := v.Y - other.Y
	z := v.Z - other.Z
	return math.Sqrt(x*x + y*y + z*z)
}

type NodeID string

type NodeStatus string

const NodeStatusRunning NodeStatus = "running"

type Node struct {
	ID       NodeID
	IP       string
	MAC      string
	Pos      Vec3
	Velocity Vec3
	Status   NodeStatus
}

type World struct {
	Width  float64
	Height float64
}

type SimulationStatus string

const (
	SimulationRunning SimulationStatus = "running"
	SimulationPaused  SimulationStatus = "paused"
)

type SimulationParams struct {
	Chaos         float64
	Speed         float64
	Range         float64
	DelayMs       int
	DropRate      float64
	BandwidthKbps int
}

type LinkState struct {
	From      NodeID
	To        NodeID
	Distance  float64
	Reachable bool
	SpeedKbps int
	DelayMs   int
	Loss      float64
}

type State struct {
	Status SimulationStatus
	World  World
	Params SimulationParams
	Nodes  []Node
	Links  []LinkState
}

type StatusEvent struct {
	Status SimulationStatus
}

type Scenario struct {
	Name     string
	World    WorldConfig
	Network  NetworkConfig
	Mobility MobilityConfig
	Nodes    NodesConfig
}

type WorldConfig struct {
	Width  float64
	Height float64
	TickMs int
}

type NetworkConfig struct {
	Subnet        string
	Range         float64
	DelayMs       int
	DropRate      float64
	BandwidthKbps int
}

type MobilityConfig struct {
	Mode  string
	Chaos float64
	Speed float64
}

type NodesConfig struct {
	Count int
	Image string
}

func (s Scenario) SimulationWorld() World {
	return World{Width: s.World.Width, Height: s.World.Height}
}

func (s Scenario) SimulationParams() SimulationParams {
	return SimulationParams{
		Chaos:         s.Mobility.Chaos,
		Speed:         s.Mobility.Speed,
		Range:         s.Network.Range,
		DelayMs:       s.Network.DelayMs,
		DropRate:      s.Network.DropRate,
		BandwidthKbps: s.Network.BandwidthKbps,
	}
}
