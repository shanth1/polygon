package httpws_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/shanth1/polygon/core/internal/adapters/mobility"
	"github.com/shanth1/polygon/core/internal/adapters/propagation"
	runtimemock "github.com/shanth1/polygon/core/internal/adapters/runtime/mock"
	"github.com/shanth1/polygon/core/internal/adapters/transport/httpws"
	"github.com/shanth1/polygon/core/internal/app"
	"github.com/shanth1/polygon/core/internal/domain"
)

func TestHTTPContract(t *testing.T) {
	server := newTestServer(t)
	response := request(t, http.MethodGet, server.URL+"/api/v1/state", nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("unexpected status: %d", response.StatusCode)
	}
	var state struct {
		Status string `json:"status"`
		Params struct {
			Speed float64 `json:"speed"`
			Chaos float64 `json:"chaos"`
		} `json:"params"`
		Nodes []map[string]any `json:"nodes"`
		Links []map[string]any `json:"links"`
	}
	decodeResponse(t, response, &state)
	if state.Status != "paused" || len(state.Nodes) != 5 || len(state.Links) != 20 {
		t.Fatalf("unexpected state: %+v", state)
	}
	if _, exists := state.Nodes[0]["velocity"]; exists {
		t.Fatal("velocity leaked into API")
	}
	if _, exists := state.Nodes[0]["mac"]; exists {
		t.Fatal("MAC leaked into API")
	}

	response = request(t, http.MethodPatch, server.URL+"/api/v1/simulation/params", []byte(`{"speed":12}`))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("unexpected patch status: %d", response.StatusCode)
	}
	var params struct {
		Speed float64 `json:"speed"`
		Chaos float64 `json:"chaos"`
	}
	decodeResponse(t, response, &params)
	if params.Speed != 12 || params.Chaos != 0.4 {
		t.Fatalf("unexpected params: %+v", params)
	}
	response = request(t, http.MethodPatch, server.URL+"/api/v1/simulation/params", []byte(`{"range":0}`))
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("unexpected validation status: %d", response.StatusCode)
	}
	_ = response.Body.Close()

	response = request(t, http.MethodPost, server.URL+"/api/v1/simulation/start", nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("unexpected start status: %d", response.StatusCode)
	}
	_ = response.Body.Close()
	response = request(t, http.MethodPost, server.URL+"/api/v1/simulation/pause", nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("unexpected pause status: %d", response.StatusCode)
	}
	_ = response.Body.Close()

	response = request(t, http.MethodPost, server.URL+"/api/v1/nodes/node-1/ping", []byte(`{"targetIp":"10.10.0.2","count":1}`))
	if response.StatusCode != http.StatusAccepted {
		t.Fatalf("unexpected ping status: %d", response.StatusCode)
	}
	_ = response.Body.Close()
	waitForLogs(t, server.URL, 2)

	response = request(t, http.MethodPost, server.URL+"/api/v1/simulation/reset", nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("unexpected reset status: %d", response.StatusCode)
	}
	_ = response.Body.Close()
	response = request(t, http.MethodGet, server.URL+"/api/v1/nodes/node-1/logs", nil)
	var logs struct {
		Lines []any `json:"lines"`
	}
	decodeResponse(t, response, &logs)
	if len(logs.Lines) != 0 {
		t.Fatalf("logs were not reset: %+v", logs.Lines)
	}

	response = request(t, http.MethodGet, server.URL+"/api/v1/nodes/unknown/logs", nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("unexpected missing node status: %d", response.StatusCode)
	}
	_ = response.Body.Close()
}

func TestWebSocketSnapshotAndStatus(t *testing.T) {
	server := newTestServer(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	url := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"
	conn, _, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	_, data, err := conn.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var event struct {
		Type      string          `json:"type"`
		Timestamp int64           `json:"timestamp"`
		Payload   json.RawMessage `json:"payload"`
	}
	if err := json.Unmarshal(data, &event); err != nil {
		t.Fatal(err)
	}
	if event.Type != "snapshot" || event.Timestamp == 0 {
		t.Fatalf("unexpected event: %+v", event)
	}
	response := request(t, http.MethodPost, server.URL+"/api/v1/simulation/start", nil)
	_ = response.Body.Close()
	_, data, err = conn.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &event); err != nil {
		t.Fatal(err)
	}
	if event.Type != "status" || string(event.Payload) != `{"status":"running"}` {
		t.Fatalf("unexpected event: %s", data)
	}
}

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	hub := httpws.NewHub()
	runtime := runtimemock.NewRuntime(hub, 1)
	service, err := app.NewSimulationService(testScenario(), runtime, nil, mobility.NewRandomWalk(2), propagation.NewDistance(), hub, 3)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Bootstrap(context.Background()); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(httpws.NewHandler(service, hub))
	t.Cleanup(func() {
		hub.Close()
		_ = service.Close(context.Background())
		server.Close()
	})
	return server
}

func waitForLogs(t *testing.T, baseURL string, count int) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		response := request(t, http.MethodGet, baseURL+"/api/v1/nodes/node-1/logs", nil)
		var logs struct {
			Lines []any `json:"lines"`
		}
		decodeResponse(t, response, &logs)
		if len(logs.Lines) >= count {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("timed out waiting for logs")
}

func request(t *testing.T, method, url string, body []byte) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, url, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func decodeResponse(t *testing.T, response *http.Response, destination any) {
	t.Helper()
	defer response.Body.Close()
	if err := json.NewDecoder(response.Body).Decode(destination); err != nil {
		t.Fatal(err)
	}
}

func testScenario() domain.Scenario {
	return domain.Scenario{
		World:    domain.WorldConfig{Width: 200, Height: 200, TickMs: 50},
		Network:  domain.NetworkConfig{Subnet: "10.10.0.0/24", Range: 75, DelayMs: 0, BandwidthKbps: 1000},
		Mobility: domain.MobilityConfig{Mode: "random_walk", Chaos: 0.4, Speed: 6},
		Nodes:    domain.NodesConfig{Count: 5, Image: "test:latest"},
	}
}
