package app

import (
	"context"
	"time"
)

type Engine struct {
	service *SimulationService
	tick    time.Duration
}

func NewEngine(service *SimulationService, tick time.Duration) *Engine {
	return &Engine{service: service, tick: tick}
}

func (e *Engine) Run(ctx context.Context) {
	ticker := time.NewTicker(e.tick)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			e.service.Step(e.tick)
		}
	}
}
