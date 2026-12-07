package tap

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"sync"

	"github.com/shanth1/polygon/core/internal/domain"
)

const frameBufferSize = 65535

type NamespaceResolver interface {
	NetworkNamespace(nodeID domain.NodeID) (string, error)
}

type endpoint interface {
	io.Reader
	io.Writer
	io.Closer
}

type Adapter struct {
	resolver  NamespaceResolver
	prefix    netip.Prefix
	mu        sync.RWMutex
	endpoints map[domain.NodeID]endpoint
}

func NewAdapter(resolver NamespaceResolver, subnet string) (*Adapter, error) {
	prefix, err := netip.ParsePrefix(subnet)
	if err != nil {
		return nil, fmt.Errorf("parse subnet: %w", err)
	}
	if !prefix.Addr().Is4() {
		return nil, errors.New("TAP requires an IPv4 subnet")
	}
	return &Adapter{
		resolver:  resolver,
		prefix:    prefix,
		endpoints: make(map[domain.NodeID]endpoint),
	}, nil
}

func (a *Adapter) Attach(ctx context.Context, node domain.Node) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	a.mu.RLock()
	_, exists := a.endpoints[node.ID]
	a.mu.RUnlock()
	if exists {
		return errors.New("node is already attached")
	}
	namespace, err := a.resolver.NetworkNamespace(node.ID)
	if err != nil {
		return fmt.Errorf("resolve network namespace: %w", err)
	}
	opened, err := openEndpoint(namespace, node, a.prefix)
	if err != nil {
		return err
	}
	a.mu.Lock()
	if _, exists := a.endpoints[node.ID]; exists {
		a.mu.Unlock()
		_ = opened.Close()
		return errors.New("node is already attached")
	}
	a.endpoints[node.ID] = opened
	a.mu.Unlock()
	return nil
}

func (a *Adapter) Detach(ctx context.Context, nodeID domain.NodeID) error {
	a.mu.Lock()
	opened, exists := a.endpoints[nodeID]
	if exists {
		delete(a.endpoints, nodeID)
	}
	a.mu.Unlock()
	if !exists {
		return errors.New("node is not attached")
	}
	if err := opened.Close(); err != nil {
		return fmt.Errorf("close TAP: %w", err)
	}
	return nil
}

func (a *Adapter) Read(ctx context.Context, nodeID domain.NodeID) (domain.Frame, error) {
	if err := ctx.Err(); err != nil {
		return domain.Frame{}, err
	}
	a.mu.RLock()
	opened, ok := a.endpoints[nodeID]
	a.mu.RUnlock()
	if !ok {
		return domain.Frame{}, errors.New("node is not attached")
	}
	buffer := make([]byte, frameBufferSize)
	read, err := opened.Read(buffer)
	if err != nil {
		return domain.Frame{}, err
	}
	return domain.Frame{
		SenderID:   nodeID,
		MediumType: domain.MediumEthernet,
		Payload:    buffer[:read],
		Meta:       make(map[string]string),
	}, nil
}

func (a *Adapter) Write(ctx context.Context, nodeID domain.NodeID, frame domain.Frame) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	a.mu.RLock()
	opened, ok := a.endpoints[nodeID]
	a.mu.RUnlock()
	if !ok {
		return errors.New("node is not attached")
	}
	written, err := opened.Write(frame.Payload)
	if err != nil {
		return err
	}
	if written != len(frame.Payload) {
		return io.ErrShortWrite
	}
	return nil
}
