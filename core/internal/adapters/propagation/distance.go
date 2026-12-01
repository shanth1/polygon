package propagation

import (
	"math"

	"github.com/shanth1/polygon/core/internal/domain"
)

type Distance struct{}

func NewDistance() *Distance {
	return &Distance{}
}

func (d *Distance) Evaluate(from, to domain.Node, params domain.SimulationParams) domain.LinkState {
	distance := from.Pos.Distance(to.Pos)
	link := domain.LinkState{
		From:     from.ID,
		To:       to.ID,
		Distance: distance,
		DelayMs:  params.DelayMs,
		Loss:     params.DropRate,
	}
	if params.Range <= 0 || distance > params.Range {
		return link
	}

	link.Reachable = true
	ratio := distance / params.Range
	link.SpeedKbps = int(math.Round(float64(params.BandwidthKbps) * (1 - ratio)))
	if link.SpeedKbps < 1 && params.BandwidthKbps > 0 {
		link.SpeedKbps = 1
	}
	link.DelayMs += int(math.Round(float64(params.DelayMs) * ratio))
	return link
}
