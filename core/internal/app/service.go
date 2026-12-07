package app

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"net/netip"
	"slices"
	"sync"
	"time"

	"github.com/shanth1/polygon/core/internal/domain"
	"github.com/shanth1/polygon/core/internal/ports"
)

var (
	ErrNotFound = errors.New("not found")
	ErrInvalid  = errors.New("invalid request")
)

type ParamsUpdate struct {
	Chaos         *float64
	Speed         *float64
	Range         *float64
	DelayMs       *int
	DropRate      *float64
	BandwidthKbps *int
}

type SimulationService struct {
	lifecycleMu sync.Mutex
	mu          sync.RWMutex
	scenario    domain.Scenario
	state       domain.State
	initial     []domain.Node
	runtime     ports.NodeRuntime
	ether       *Ether
	mobility    ports.MobilityModel
	propagation ports.PropagationModel
	events      ports.EventSink
	ctx         context.Context
	cancel      context.CancelFunc
	closed      bool
}

func NewSimulationService(
	scenario domain.Scenario,
	runtime ports.NodeRuntime,
	medium ports.MediumAdapter,
	mobility ports.MobilityModel,
	propagation ports.PropagationModel,
	events ports.EventSink,
	seed int64,
) (*SimulationService, error) {
	nodes, err := createNodes(scenario, seed)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	service := &SimulationService{
		scenario:    scenario,
		initial:     slices.Clone(nodes),
		runtime:     runtime,
		mobility:    mobility,
		propagation: propagation,
		events:      events,
		ctx:         ctx,
		cancel:      cancel,
	}
	service.state = domain.State{
		Status: domain.SimulationPaused,
		World:  scenario.SimulationWorld(),
		Params: scenario.SimulationParams(),
		Nodes:  nodes,
	}
	service.state.Links = service.calculateLinks(nodes, service.state.Params)
	if medium != nil {
		service.ether = NewEther(service.ctx, medium, service, events, seed)
	}
	return service, nil
}

func (s *SimulationService) Bootstrap(ctx context.Context) error {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()
	if s.closed {
		return errors.New("simulation service is closed")
	}
	s.mu.RLock()
	nodes := slices.Clone(s.state.Nodes)
	s.mu.RUnlock()
	if err := s.runtime.Start(ctx, nodes, s.scenario.Network.Subnet); err != nil {
		return fmt.Errorf("start runtime: %w", err)
	}
	if err := s.attachNodes(ctx, nodes); err != nil {
		stopErr := s.runtime.Stop(context.Background())
		return errors.Join(err, stopErr)
	}
	s.publishSnapshot()
	return nil
}

func (s *SimulationService) Close(ctx context.Context) error {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	s.cancel()
	var etherErr error
	if s.ether != nil {
		etherErr = s.ether.Close(ctx)
	}
	runtimeErr := s.runtime.Stop(ctx)
	if runtimeErr != nil {
		runtimeErr = fmt.Errorf("stop runtime: %w", runtimeErr)
	}
	return errors.Join(etherErr, runtimeErr)
}

func (s *SimulationService) State() domain.State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneState(s.state)
}

func (s *SimulationService) Start() {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()
	if s.closed {
		return
	}
	s.mu.Lock()
	s.state.Status = domain.SimulationRunning
	s.mu.Unlock()
	s.publishStatus()
}

func (s *SimulationService) Pause() {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()
	if s.closed {
		return
	}
	s.mu.Lock()
	s.state.Status = domain.SimulationPaused
	s.mu.Unlock()
	s.publishStatus()
}

func (s *SimulationService) Reset(ctx context.Context) error {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()
	if s.closed {
		return errors.New("simulation service is closed")
	}
	s.mu.Lock()
	s.state.Status = domain.SimulationPaused
	nodes := slices.Clone(s.state.Nodes)
	s.mu.Unlock()

	detachErr := s.detachNodes(ctx, nodes)
	stopErr := s.runtime.Stop(ctx)
	if err := errors.Join(detachErr, stopErr); err != nil {
		return err
	}
	initial := slices.Clone(s.initial)
	if err := s.runtime.Start(ctx, initial, s.scenario.Network.Subnet); err != nil {
		return fmt.Errorf("start runtime: %w", err)
	}
	if err := s.attachNodes(ctx, initial); err != nil {
		stopErr := s.runtime.Stop(context.Background())
		return errors.Join(err, stopErr)
	}

	s.mu.Lock()
	s.state.Nodes = initial
	s.state.Links = s.calculateLinks(s.state.Nodes, s.state.Params)
	s.mu.Unlock()
	s.publishStatus()
	s.publishSnapshot()
	return nil
}

func (s *SimulationService) attachNodes(ctx context.Context, nodes []domain.Node) error {
	if s.ether == nil {
		return nil
	}
	attached := make([]domain.Node, 0, len(nodes))
	for _, node := range nodes {
		if err := s.ether.Attach(ctx, node); err != nil {
			rollbackErr := s.detachNodes(context.Background(), attached)
			return errors.Join(fmt.Errorf("attach %s: %w", node.ID, err), rollbackErr)
		}
		attached = append(attached, node)
	}
	return nil
}

func (s *SimulationService) detachNodes(ctx context.Context, nodes []domain.Node) error {
	if s.ether == nil {
		return nil
	}
	var errs []error
	for _, node := range nodes {
		if err := s.ether.Detach(ctx, node.ID); err != nil {
			errs = append(errs, fmt.Errorf("detach %s: %w", node.ID, err))
		}
	}
	return errors.Join(errs...)
}

func (s *SimulationService) UpdateParams(update ParamsUpdate) (domain.SimulationParams, error) {
	s.mu.Lock()
	params := s.state.Params
	applyParamsUpdate(&params, update)
	if err := validateParams(params); err != nil {
		s.mu.Unlock()
		return domain.SimulationParams{}, err
	}
	s.state.Params = params
	s.state.Links = s.calculateLinks(s.state.Nodes, params)
	s.mu.Unlock()
	s.publishSnapshot()
	return params, nil
}

func (s *SimulationService) Ping(sourceID domain.NodeID, targetIP string, count int) error {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()
	if s.closed {
		return errors.New("simulation service is closed")
	}
	if count <= 0 {
		return fmt.Errorf("%w: count must be positive", ErrInvalid)
	}
	if _, err := netip.ParseAddr(targetIP); err != nil {
		return fmt.Errorf("%w: invalid targetIp", ErrInvalid)
	}

	s.mu.RLock()
	var source, target domain.Node
	var link domain.LinkState
	for _, node := range s.state.Nodes {
		if node.ID == sourceID {
			source = node
		}
		if node.IP == targetIP {
			target = node
		}
	}
	for _, candidate := range s.state.Links {
		if candidate.From == sourceID && candidate.To == target.ID {
			link = candidate
		}
	}
	radioRange := s.state.Params.Range
	s.mu.RUnlock()

	if source.ID == "" {
		return fmt.Errorf("%w: source node", ErrNotFound)
	}
	if target.ID == "" {
		return fmt.Errorf("%w: target node", ErrNotFound)
	}
	if source.ID == target.ID {
		return fmt.Errorf("%w: source and target must differ", ErrInvalid)
	}

	request := domain.PingRequest{
		SourceID: source.ID,
		TargetID: target.ID,
		TargetIP: target.IP,
		Count:    count,
		Range:    radioRange,
		Link:     link,
	}
	results, err := s.runtime.Ping(s.ctx, request)
	if err != nil {
		return fmt.Errorf("start ping: %w", err)
	}
	if s.ether == nil {
		go s.publishPingResults(request, results)
	} else {
		go func() {
			for range results {
			}
		}()
	}
	return nil
}

func (s *SimulationService) Logs(nodeID domain.NodeID) ([]domain.LogLine, error) {
	s.mu.RLock()
	found := false
	for _, node := range s.state.Nodes {
		if node.ID == nodeID {
			found = true
			break
		}
	}
	s.mu.RUnlock()
	if !found {
		return nil, fmt.Errorf("%w: node", ErrNotFound)
	}
	lines, err := s.runtime.Logs(nodeID)
	if err != nil {
		return nil, fmt.Errorf("read logs: %w", err)
	}
	return lines, nil
}

func (s *SimulationService) Step(delta time.Duration) {
	s.mu.Lock()
	if s.state.Status != domain.SimulationRunning {
		s.mu.Unlock()
		return
	}
	changed := false
	for i, node := range s.state.Nodes {
		updated := s.mobility.Step(node, s.state.World, s.state.Params, delta)
		changed = changed || updated.Pos != node.Pos
		s.state.Nodes[i] = updated
	}
	if !changed {
		s.mu.Unlock()
		return
	}
	s.state.Links = s.calculateLinks(s.state.Nodes, s.state.Params)
	snapshot := cloneState(s.state)
	s.mu.Unlock()
	s.events.Publish(domain.Event{Type: domain.EventSnapshot, Timestamp: time.Now().UnixMilli(), Payload: snapshot})
}

func (s *SimulationService) calculateLinks(nodes []domain.Node, params domain.SimulationParams) []domain.LinkState {
	links := make([]domain.LinkState, 0, len(nodes)*(len(nodes)-1))
	for _, from := range nodes {
		for _, to := range nodes {
			if from.ID != to.ID {
				links = append(links, s.propagation.Evaluate(from, to, params))
			}
		}
	}
	return links
}

func (s *SimulationService) publishPingResults(request domain.PingRequest, results <-chan domain.PingResult) {
	for result := range results {
		s.events.Publish(domain.Event{
			Type:      domain.EventPacket,
			Timestamp: time.Now().UnixMilli(),
			Payload: domain.PacketEvent{
				From:      request.SourceID,
				To:        request.TargetID,
				Protocol:  "icmp",
				SizeBytes: 98,
				Delivered: result.Delivered,
				DelayMs:   result.DelayMs,
			},
		})
	}
}

func (s *SimulationService) publishStatus() {
	s.mu.RLock()
	status := s.state.Status
	s.mu.RUnlock()
	s.events.Publish(domain.Event{
		Type:      domain.EventStatus,
		Timestamp: time.Now().UnixMilli(),
		Payload:   domain.StatusEvent{Status: status},
	})
}

func (s *SimulationService) publishSnapshot() {
	s.events.Publish(domain.Event{
		Type:      domain.EventSnapshot,
		Timestamp: time.Now().UnixMilli(),
		Payload:   s.State(),
	})
}

func createNodes(scenario domain.Scenario, seed int64) ([]domain.Node, error) {
	prefix, err := netip.ParsePrefix(scenario.Network.Subnet)
	if err != nil {
		return nil, fmt.Errorf("parse subnet: %w", err)
	}
	rng := rand.New(rand.NewSource(seed))
	nodes := make([]domain.Node, 0, scenario.Nodes.Count)
	address := prefix.Addr()
	for i := 0; i < scenario.Nodes.Count; i++ {
		address = address.Next()
		if !address.IsValid() || !prefix.Contains(address) {
			return nil, errors.New("subnet does not contain enough node addresses")
		}
		nodes = append(nodes, domain.Node{
			ID:     domain.NodeID(fmt.Sprintf("node-%d", i+1)),
			IP:     address.String(),
			MAC:    fmt.Sprintf("02:00:00:00:00:%02x", i+1),
			Pos:    domain.Vec3{X: rng.Float64() * scenario.World.Width, Y: rng.Float64() * scenario.World.Height},
			Status: domain.NodeStatusRunning,
		})
	}
	return nodes, nil
}

func applyParamsUpdate(params *domain.SimulationParams, update ParamsUpdate) {
	if update.Chaos != nil {
		params.Chaos = *update.Chaos
	}
	if update.Speed != nil {
		params.Speed = *update.Speed
	}
	if update.Range != nil {
		params.Range = *update.Range
	}
	if update.DelayMs != nil {
		params.DelayMs = *update.DelayMs
	}
	if update.DropRate != nil {
		params.DropRate = *update.DropRate
	}
	if update.BandwidthKbps != nil {
		params.BandwidthKbps = *update.BandwidthKbps
	}
}

func validateParams(params domain.SimulationParams) error {
	if params.Chaos < 0 || params.Chaos > 1 {
		return fmt.Errorf("%w: chaos must be between 0 and 1", ErrInvalid)
	}
	if params.Speed < 0 {
		return fmt.Errorf("%w: speed cannot be negative", ErrInvalid)
	}
	if params.Range <= 0 {
		return fmt.Errorf("%w: range must be positive", ErrInvalid)
	}
	if params.DelayMs < 0 {
		return fmt.Errorf("%w: delayMs cannot be negative", ErrInvalid)
	}
	if params.DropRate < 0 || params.DropRate > 1 {
		return fmt.Errorf("%w: dropRate must be between 0 and 1", ErrInvalid)
	}
	if params.BandwidthKbps <= 0 {
		return fmt.Errorf("%w: bandwidthKbps must be positive", ErrInvalid)
	}
	return nil
}

func cloneState(state domain.State) domain.State {
	state.Nodes = slices.Clone(state.Nodes)
	state.Links = slices.Clone(state.Links)
	return state
}
