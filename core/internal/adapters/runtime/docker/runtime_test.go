package docker

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/network"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/shanth1/polygon/core/internal/domain"
)

type dockerSink struct{}

func (dockerSink) Publish(event domain.Event) {}

type fakeDockerClient struct {
	mu          sync.Mutex
	configs     map[string]*container.Config
	hostConfigs map[string]*container.HostConfig
	names       map[string]string
	active      map[string]bool
	startCalls  int
	failStartAt int
}

func newFakeDockerClient() *fakeDockerClient {
	return &fakeDockerClient{
		configs:     make(map[string]*container.Config),
		hostConfigs: make(map[string]*container.HostConfig),
		names:       make(map[string]string),
		active:      make(map[string]bool),
	}
}

func (c *fakeDockerClient) ContainerCreate(ctx context.Context, config *container.Config, hostConfig *container.HostConfig, networkingConfig *network.NetworkingConfig, platform *ocispec.Platform, containerName string) (container.CreateResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	id := fmt.Sprintf("container-%d", len(c.configs)+1)
	c.configs[id] = config
	c.hostConfigs[id] = hostConfig
	c.names[id] = containerName
	c.active[id] = false
	return container.CreateResponse{ID: id}, nil
}

func (c *fakeDockerClient) ContainerStart(ctx context.Context, containerID string, options container.StartOptions) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.startCalls++
	if c.startCalls == c.failStartAt {
		return errors.New("start failed")
	}
	c.active[containerID] = true
	return nil
}

func (c *fakeDockerClient) ContainerInspect(ctx context.Context, containerID string) (container.InspectResponse, error) {
	return container.InspectResponse{ContainerJSONBase: &container.ContainerJSONBase{State: &container.State{Pid: 1000}}}, nil
}

func (c *fakeDockerClient) ContainerLogs(ctx context.Context, containerID string, options container.LogsOptions) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(nil)), nil
}

func (c *fakeDockerClient) ContainerRemove(ctx context.Context, containerID string, options container.RemoveOptions) error {
	c.mu.Lock()
	delete(c.active, containerID)
	c.mu.Unlock()
	return nil
}

func (c *fakeDockerClient) ContainerExecCreate(ctx context.Context, containerID string, config container.ExecOptions) (container.ExecCreateResponse, error) {
	return container.ExecCreateResponse{}, errors.New("not implemented")
}

func (c *fakeDockerClient) ContainerExecAttach(ctx context.Context, execID string, config container.ExecAttachOptions) (types.HijackedResponse, error) {
	return types.HijackedResponse{}, errors.New("not implemented")
}

func (c *fakeDockerClient) ContainerExecInspect(ctx context.Context, execID string) (container.ExecInspect, error) {
	return container.ExecInspect{}, errors.New("not implemented")
}

func (c *fakeDockerClient) Ping(ctx context.Context) (types.Ping, error) {
	return types.Ping{}, nil
}

func (c *fakeDockerClient) Close() error {
	return nil
}

func TestRuntimeCreatesIsolatedNodes(t *testing.T) {
	api := newFakeDockerClient()
	runtime := newRuntime(api, dockerSink{}, "demo:latest", "test")
	nodes := testNodes()
	if err := runtime.Start(context.Background(), nodes, "10.10.0.0/24"); err != nil {
		t.Fatal(err)
	}
	if len(api.configs) != len(nodes) {
		t.Fatalf("unexpected container count: %d", len(api.configs))
	}
	for id, config := range api.configs {
		if api.hostConfigs[id].NetworkMode != "none" {
			t.Fatalf("container %s uses Docker networking", id)
		}
		if config.Image != "demo:latest" || config.Labels["io.polygon.run"] != "test" {
			t.Fatalf("unexpected container config: %+v", config)
		}
		nodeID := domain.NodeID(config.Labels["io.polygon.node"])
		node := findNode(t, nodes, nodeID)
		if api.names[id] != "polygon-"+string(nodeID) || config.Hostname != string(nodeID) || config.Labels["io.polygon.ip"] != node.IP {
			t.Fatalf("unclear container identity for %s: name=%s config=%+v", nodeID, api.names[id], config)
		}
		if !reflect.DeepEqual(config.Env, nodeEnvironment(node, nodes, "10.10.0.0/24")) {
			t.Fatalf("unexpected environment for %s: %v", nodeID, config.Env)
		}
	}
	if err := runtime.Stop(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(api.active) != 0 {
		t.Fatalf("containers were not removed: %v", api.active)
	}
}

func TestRuntimeStartRollback(t *testing.T) {
	api := newFakeDockerClient()
	api.failStartAt = 2
	runtime := newRuntime(api, dockerSink{}, "demo:latest", "test")
	if err := runtime.Start(context.Background(), testNodes(), "10.10.0.0/24"); err == nil {
		t.Fatal("expected start failure")
	}
	if len(api.active) != 0 {
		t.Fatalf("partial containers were not removed: %v", api.active)
	}
}

func TestNodeEnvironment(t *testing.T) {
	nodes := testNodes()
	environment := nodeEnvironment(nodes[0], nodes, "10.10.0.0/24")
	expected := []string{
		"POLYGON_NODE_ID=node-1",
		"POLYGON_NODE_IP=10.10.0.1",
		"POLYGON_SUBNET=10.10.0.0/24",
		"POLYGON_PEERS=10.10.0.2,10.10.0.3",
	}
	if !reflect.DeepEqual(environment, expected) {
		t.Fatalf("unexpected environment: %v", environment)
	}
}

func TestLineWriter(t *testing.T) {
	var lines []string
	writer := &lineWriter{emit: func(line string) {
		lines = append(lines, line)
	}}
	if _, err := writer.Write([]byte("first\nsec")); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Write([]byte("ond\r\nthird")); err != nil {
		t.Fatal(err)
	}
	writer.Close()
	if !reflect.DeepEqual(lines, []string{"first", "second", "third"}) {
		t.Fatalf("unexpected lines: %v", lines)
	}
}

func TestPingCommandOutputIsNotMarkedAsResult(t *testing.T) {
	runtime := newRuntime(newFakeDockerClient(), dockerSink{}, "demo:latest", "test")
	runtime.emitCommandOutput("node-1", "stdout", "1 packets transmitted, 0 packets received, 100% packet loss")
	lines, err := runtime.Logs("node-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0].Kind != domain.LogKindOutput || lines[0].Stream != "stdout" {
		t.Fatalf("raw ping output was misclassified: %+v", lines)
	}
}

func TestPingSummary(t *testing.T) {
	request := domain.PingRequest{SourceID: "node-1", TargetID: "node-2", TargetIP: "10.10.0.2", Count: 3}
	expected := "PING #4 node-1->node-2 (10.10.0.2) complete: sent=3 delivered=1 failed=2"
	if summary := pingSummary(4, request, 1); summary != expected {
		t.Fatalf("unexpected ping summary: %s", summary)
	}
}

func TestPingDelay(t *testing.T) {
	if delay := pingDelay("64 bytes from 10.10.0.2: seq=0 ttl=64 time=12.6 ms"); delay != 13 {
		t.Fatalf("unexpected delay: %d", delay)
	}
	if delay := pingDelay("no replies"); delay != 0 {
		t.Fatalf("unexpected delay without reply: %d", delay)
	}
	if command := strings.Join(pingCommand("10.10.0.2"), " "); command != "ping -n -c 1 -W 1 10.10.0.2" {
		t.Fatalf("unexpected ping command: %s", command)
	}
}

func testNodes() []domain.Node {
	return []domain.Node{
		{ID: "node-1", IP: "10.10.0.1"},
		{ID: "node-2", IP: "10.10.0.2"},
		{ID: "node-3", IP: "10.10.0.3"},
	}
}

func findNode(t *testing.T, nodes []domain.Node, id domain.NodeID) domain.Node {
	t.Helper()
	for _, node := range nodes {
		if node.ID == id {
			return node
		}
	}
	t.Fatalf("node %s not found", id)
	return domain.Node{}
}
