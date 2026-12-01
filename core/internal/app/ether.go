package app

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math/rand"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/shanth1/polygon/core/internal/domain"
	"github.com/shanth1/polygon/core/internal/ports"
)

type Topology interface {
	State() domain.State
}

type Ether struct {
	medium   ports.MediumAdapter
	topology Topology
	events   ports.EventSink
	ctx      context.Context
	cancel   context.CancelFunc
	mu       sync.Mutex
	wg       sync.WaitGroup
	attached map[domain.NodeID]context.CancelFunc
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
		attached: make(map[domain.NodeID]context.CancelFunc),
		rng:      rand.New(rand.NewSource(seed)),
	}
}

func (e *Ether) Attach(ctx context.Context, node domain.Node) error {
	e.mu.Lock()
	if _, exists := e.attached[node.ID]; exists {
		e.mu.Unlock()
		return errors.New("node is already attached")
	}
	e.mu.Unlock()
	if err := e.medium.Attach(ctx, node); err != nil {
		return fmt.Errorf("attach medium: %w", err)
	}

	readCtx, cancel := context.WithCancel(e.ctx)
	e.mu.Lock()
	e.attached[node.ID] = cancel
	e.wg.Add(1)
	e.mu.Unlock()
	go e.readLoop(readCtx, node.ID)
	return nil
}

func (e *Ether) Detach(ctx context.Context, nodeID domain.NodeID) error {
	e.mu.Lock()
	cancel, exists := e.attached[nodeID]
	if exists {
		cancel()
		delete(e.attached, nodeID)
	}
	e.mu.Unlock()
	if !exists {
		return errors.New("node is not attached")
	}
	if err := e.medium.Detach(ctx, nodeID); err != nil {
		return fmt.Errorf("detach medium: %w", err)
	}
	return nil
}

func (e *Ether) Close() {
	e.mu.Lock()
	e.cancel()
	for id, cancel := range e.attached {
		cancel()
		delete(e.attached, id)
	}
	e.mu.Unlock()
	e.wg.Wait()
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

func (e *Ether) readLoop(ctx context.Context, nodeID domain.NodeID) {
	defer e.wg.Done()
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
