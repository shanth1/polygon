package docker

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/client"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/shanth1/polygon/core/internal/domain"
	"github.com/shanth1/polygon/core/internal/ports"
)

const (
	logHistoryLimit = 500
	containerPrefix = "polygon"
)

type dockerClient interface {
	ContainerCreate(ctx context.Context, config *container.Config, hostConfig *container.HostConfig, networkingConfig *network.NetworkingConfig, platform *ocispec.Platform, containerName string) (container.CreateResponse, error)
	ContainerStart(ctx context.Context, containerID string, options container.StartOptions) error
	ContainerInspect(ctx context.Context, containerID string) (container.InspectResponse, error)
	ContainerLogs(ctx context.Context, containerID string, options container.LogsOptions) (io.ReadCloser, error)
	ContainerRemove(ctx context.Context, containerID string, options container.RemoveOptions) error
	ContainerExecCreate(ctx context.Context, containerID string, config container.ExecOptions) (container.ExecCreateResponse, error)
	ContainerExecAttach(ctx context.Context, execID string, config container.ExecAttachOptions) (types.HijackedResponse, error)
	ContainerExecInspect(ctx context.Context, execID string) (container.ExecInspect, error)
	Ping(ctx context.Context) (types.Ping, error)
	Close() error
}

type containerNode struct {
	containerID string
	pid         int
}

type Runtime struct {
	client dockerClient
	events ports.EventSink
	image  string
	runID  string

	mu      sync.RWMutex
	nodes   map[domain.NodeID]containerNode
	logs    map[domain.NodeID][]domain.LogLine
	streams map[uint64]io.Closer
	nextID  uint64
	ctx     context.Context
	cancel  context.CancelFunc
	running bool
	wg      sync.WaitGroup
}

func NewRuntime(ctx context.Context, events ports.EventSink, image string) (*Runtime, error) {
	api, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("create Docker client: %w", err)
	}
	if _, err := api.Ping(ctx); err != nil {
		_ = api.Close()
		return nil, fmt.Errorf("connect to Docker daemon: %w", err)
	}
	identifier := make([]byte, 6)
	if _, err := rand.Read(identifier); err != nil {
		_ = api.Close()
		return nil, fmt.Errorf("create runtime identifier: %w", err)
	}
	return newRuntime(api, events, image, hex.EncodeToString(identifier)), nil
}

func newRuntime(api dockerClient, events ports.EventSink, image, runID string) *Runtime {
	return &Runtime{
		client:  api,
		events:  events,
		image:   image,
		runID:   runID,
		nodes:   make(map[domain.NodeID]containerNode),
		logs:    make(map[domain.NodeID][]domain.LogLine),
		streams: make(map[uint64]io.Closer),
	}
}

func (r *Runtime) Start(ctx context.Context, nodes []domain.Node, subnet string) error {
	r.mu.Lock()
	if r.running {
		r.mu.Unlock()
		return errors.New("runtime is already running")
	}
	if strings.TrimSpace(r.image) == "" {
		r.mu.Unlock()
		return errors.New("node image is required")
	}
	r.ctx, r.cancel = context.WithCancel(context.Background())
	r.nodes = make(map[domain.NodeID]containerNode, len(nodes))
	r.logs = make(map[domain.NodeID][]domain.LogLine, len(nodes))
	r.streams = make(map[uint64]io.Closer)
	r.running = true
	r.mu.Unlock()

	for _, node := range nodes {
		if err := r.startNode(node, nodes, subnet); err != nil {
			stopErr := r.Stop(context.Background())
			return errors.Join(fmt.Errorf("start %s: %w", node.ID, err), stopErr)
		}
	}
	return nil
}

func (r *Runtime) startNode(node domain.Node, nodes []domain.Node, subnet string) error {
	created, err := r.client.ContainerCreate(r.ctx, &container.Config{
		Image: r.image,
		Env:   nodeEnvironment(node, nodes, subnet),
		Labels: map[string]string{
			"io.polygon.managed": "true",
			"io.polygon.run":     r.runID,
			"io.polygon.node":    string(node.ID),
		},
	}, &container.HostConfig{NetworkMode: "none"}, nil, nil, r.containerName(node.ID))
	if err != nil {
		return fmt.Errorf("create container: %w", err)
	}
	if err := r.client.ContainerStart(r.ctx, created.ID, container.StartOptions{}); err != nil {
		_ = r.client.ContainerRemove(context.Background(), created.ID, container.RemoveOptions{Force: true})
		return fmt.Errorf("start container: %w", err)
	}
	inspected, err := r.client.ContainerInspect(r.ctx, created.ID)
	if err != nil {
		_ = r.client.ContainerRemove(context.Background(), created.ID, container.RemoveOptions{Force: true})
		return fmt.Errorf("inspect container: %w", err)
	}
	if inspected.State == nil || inspected.State.Pid <= 0 {
		_ = r.client.ContainerRemove(context.Background(), created.ID, container.RemoveOptions{Force: true})
		return errors.New("container network namespace is unavailable")
	}

	r.mu.Lock()
	r.nodes[node.ID] = containerNode{containerID: created.ID, pid: inspected.State.Pid}
	r.logs[node.ID] = nil
	r.mu.Unlock()
	if err := r.followLogs(node.ID, created.ID); err != nil {
		return err
	}
	return nil
}

func (r *Runtime) Stop(ctx context.Context) error {
	r.mu.Lock()
	if !r.running {
		r.mu.Unlock()
		return nil
	}
	r.cancel()
	r.running = false
	nodes := make(map[domain.NodeID]containerNode, len(r.nodes))
	for id, node := range r.nodes {
		nodes[id] = node
	}
	streams := make([]io.Closer, 0, len(r.streams))
	for _, stream := range r.streams {
		streams = append(streams, stream)
	}
	r.streams = make(map[uint64]io.Closer)
	r.mu.Unlock()

	for _, stream := range streams {
		_ = stream.Close()
	}
	r.wg.Wait()

	var errs []error
	for id, node := range nodes {
		if err := r.client.ContainerRemove(ctx, node.containerID, container.RemoveOptions{Force: true}); err != nil {
			errs = append(errs, fmt.Errorf("remove %s: %w", id, err))
		}
	}
	return errors.Join(errs...)
}

func (r *Runtime) NetworkNamespace(nodeID domain.NodeID) (string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	node, ok := r.nodes[nodeID]
	if !r.running || !ok {
		return "", errors.New("node is not running")
	}
	return fmt.Sprintf("/proc/%d/ns/net", node.pid), nil
}

func (r *Runtime) Logs(nodeID domain.NodeID) ([]domain.LogLine, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	lines, ok := r.logs[nodeID]
	if !ok {
		return nil, errors.New("node is not running")
	}
	return append([]domain.LogLine(nil), lines...), nil
}

func (r *Runtime) Close() error {
	return r.client.Close()
}

func (r *Runtime) containerName(nodeID domain.NodeID) string {
	return fmt.Sprintf("%s-%s-%s", containerPrefix, r.runID, nodeID)
}

func (r *Runtime) registerStream(stream io.Closer) (uint64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.running {
		_ = stream.Close()
		return 0, errors.New("runtime is not running")
	}
	r.nextID++
	id := r.nextID
	r.streams[id] = stream
	return id, nil
}

func (r *Runtime) unregisterStream(id uint64) {
	r.mu.Lock()
	delete(r.streams, id)
	r.mu.Unlock()
}

func (r *Runtime) emitLog(nodeID domain.NodeID, kind domain.LogKind, stream, line string) {
	entry := domain.LogLine{Timestamp: time.Now().UnixMilli(), Kind: kind, Stream: stream, Line: line}
	r.mu.Lock()
	lines := append(r.logs[nodeID], entry)
	if len(lines) > logHistoryLimit {
		lines = lines[len(lines)-logHistoryLimit:]
	}
	r.logs[nodeID] = lines
	r.mu.Unlock()
	r.events.Publish(domain.Event{
		Type:      domain.EventLog,
		Timestamp: entry.Timestamp,
		Payload:   domain.LogEvent{NodeID: nodeID, Kind: kind, Stream: stream, Line: line},
	})
}

func nodeEnvironment(node domain.Node, nodes []domain.Node, subnet string) []string {
	peers := make([]string, 0, len(nodes)-1)
	for _, peer := range nodes {
		if peer.ID != node.ID {
			peers = append(peers, peer.IP)
		}
	}
	return []string{
		"POLYGON_NODE_ID=" + string(node.ID),
		"POLYGON_NODE_IP=" + node.IP,
		"POLYGON_SUBNET=" + subnet,
		"POLYGON_PEERS=" + strings.Join(peers, ","),
	}
}

func pingCommand(targetIP string) []string {
	return []string{"ping", "-n", "-c", "1", "-W", "1", targetIP}
}

func pingSummary(request domain.PingRequest, delivered int) string {
	return "PING " + string(request.SourceID) + "->" + string(request.TargetID) + " complete: sent=" + strconv.Itoa(request.Count) + " delivered=" + strconv.Itoa(delivered)
}
