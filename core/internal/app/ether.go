package app

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math/rand"
	"net"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/shanth1/polygon/core/internal/domain"
	"github.com/shanth1/polygon/core/internal/ports"
)

type Topology interface {
	State() domain.State
}

type attachment struct {
	cancel context.CancelFunc
	done   chan struct{}
}

type Ether struct {
	medium   ports.MediumAdapter
	topology Topology
	events   ports.EventSink
	ctx      context.Context
	cancel   context.CancelFunc
	mu       sync.Mutex
	attached map[domain.NodeID]*attachment
	closed   bool
	rng      *rand.Rand
}

func NewEther(ctx context.Context, medium ports.MediumAdapter, topology Topology, events ports.EventSink, seed int64) *Ether {
	etherCtx, cancel := context.WithCancel(ctx)
	return &Ether{
		medium:   medium,
		topology: topology,
		events:   events,
		ctx:      etherCtx,
		cancel:   cancel,
		attached: make(map[domain.NodeID]*attachment),
		rng:      rand.New(rand.NewSource(seed)),
	}
}

func (e *Ether) Attach(ctx context.Context, node domain.Node) error {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return errors.New("ether is closed")
	}
	if _, exists := e.attached[node.ID]; exists {
		e.mu.Unlock()
		return errors.New("node is already attached")
	}
	e.mu.Unlock()
	if err := e.medium.Attach(ctx, node); err != nil {
		return fmt.Errorf("attach medium: %w", err)
	}

	readCtx, cancel := context.WithCancel(e.ctx)
	current := &attachment{cancel: cancel, done: make(chan struct{})}
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		cancel()
		return errors.Join(errors.New("ether is closed"), e.medium.Detach(ctx, node.ID))
	}
	if _, exists := e.attached[node.ID]; exists {
		e.mu.Unlock()
		cancel()
		return errors.Join(errors.New("node is already attached"), e.medium.Detach(ctx, node.ID))
	}
	e.attached[node.ID] = current
	e.mu.Unlock()
	go e.readLoop(readCtx, node.ID, current.done)
	return nil
}

func (e *Ether) Detach(ctx context.Context, nodeID domain.NodeID) error {
	e.mu.Lock()
	current, exists := e.attached[nodeID]
	if exists {
		delete(e.attached, nodeID)
		current.cancel()
	}
	e.mu.Unlock()
	if !exists {
		return errors.New("node is not attached")
	}
	detachErr := e.medium.Detach(ctx, nodeID)
	select {
	case <-current.done:
	case <-ctx.Done():
		return errors.Join(detachErr, ctx.Err())
	}
	if detachErr != nil {
		return fmt.Errorf("detach medium: %w", detachErr)
	}
	return nil
}

func (e *Ether) Close(ctx context.Context) error {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return nil
	}
	e.closed = true
	e.cancel()
	ids := make([]domain.NodeID, 0, len(e.attached))
	for id := range e.attached {
		ids = append(ids, id)
	}
	e.mu.Unlock()
	slices.Sort(ids)
	var errs []error
	for _, id := range ids {
		if err := e.Detach(ctx, id); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (e *Ether) Forward(ctx context.Context, frame domain.Frame) error {
	if len(frame.Payload) < 14 {
		return errors.New("ethernet frame is too short")
	}
	state := e.topology.State()
	nodes := make(map[domain.NodeID]domain.Node, len(state.Nodes))
	for _, node := range state.Nodes {
		nodes[node.ID] = node
	}
	if _, exists := nodes[frame.SenderID]; !exists {
		return errors.New("sender node not found")
	}

	destination := net.HardwareAddr(frame.Payload[:6]).String()
	broadcast := destination == "ff:ff:ff:ff:ff:ff"
	var recipients []domain.Node
	for _, node := range state.Nodes {
		if node.ID == frame.SenderID {
			continue
		}
		link := findLink(state.Links, frame.SenderID, node.ID)
		if broadcast && link.Reachable {
			recipients = append(recipients, node)
		}
		if !broadcast && strings.EqualFold(node.MAC, destination) {
			recipients = append(recipients, node)
		}
	}
	if !broadcast && len(recipients) == 0 {
		return errors.New("destination node not found")
	}

	for _, recipient := range recipients {
		if err := e.forwardTo(ctx, frame, recipient.ID, findLink(state.Links, frame.SenderID, recipient.ID)); err != nil {
			return err
		}
	}
	return nil
}

func (e *Ether) forwardTo(ctx context.Context, frame domain.Frame, target domain.NodeID, link domain.LinkState) error {
	delivered := link.Reachable && e.randomFloat() >= link.Loss
	if link.Reachable {
		timer := time.NewTimer(time.Duration(link.DelayMs) * time.Millisecond)
		select {
		case <-timer.C:
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		}
	}
	if delivered {
		outbound := frame
		outbound.Payload = bytes.Clone(frame.Payload)
		if err := e.medium.Write(ctx, target, outbound); err != nil {
			return fmt.Errorf("write frame: %w", err)
		}
	}
	e.events.Publish(domain.Event{
		Type:      domain.EventPacket,
		Timestamp: time.Now().UnixMilli(),
		Payload: domain.PacketEvent{
			From:      frame.SenderID,
			To:        target,
			Protocol:  frameProtocol(frame),
			SizeBytes: len(frame.Payload),
			Delivered: delivered,
			DelayMs:   link.DelayMs,
		},
	})
	return nil
}

func (e *Ether) readLoop(ctx context.Context, nodeID domain.NodeID, done chan struct{}) {
	defer close(done)
	for {
		frame, err := e.medium.Read(ctx, nodeID)
		if err != nil {
			return
		}
		if err := e.Forward(ctx, frame); err != nil && ctx.Err() != nil {
			return
		}
	}
}

func (e *Ether) randomFloat() float64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.rng.Float64()
}

func findLink(links []domain.LinkState, from, to domain.NodeID) domain.LinkState {
	for _, link := range links {
		if link.From == from && link.To == to {
			return link
		}
	}
	return domain.LinkState{From: from, To: to, Loss: 1}
}

func frameProtocol(frame domain.Frame) string {
	etherType := binary.BigEndian.Uint16(frame.Payload[12:14])
	switch etherType {
	case 0x0806:
		return "arp"
	case 0x0800:
		if len(frame.Payload) >= 24 {
			switch frame.Payload[23] {
			case 1:
				return "icmp"
			case 6:
				return "tcp"
			case 17:
				return "udp"
			}
		}
	}
	if protocol := frame.Meta["protocol"]; protocol != "" {
		return protocol
	}
	return "unknown"
}
