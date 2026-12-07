package yaml

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadExample(t *testing.T) {
	path := filepath.Join("..", "..", "..", "..", "..", "configs", "scenario.example.yaml")
	scenario, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if scenario.Name != "mvp-default" || scenario.Nodes.Count != 5 || scenario.World.TickMs != 50 {
		t.Fatalf("unexpected scenario: %+v", scenario)
	}
	if scenario.Network.Subnet != "10.10.0.0/24" || scenario.SimulationParams().BandwidthKbps != 1000 {
		t.Fatalf("unexpected scenario: %+v", scenario)
	}
}

func TestLoadRejectsUnknownFields(t *testing.T) {
	path := writeScenario(t, validScenario+"\nunknown: true\n")
	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "field unknown not found") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLoadRejectsInvalidDropRate(t *testing.T) {
	path := writeScenario(t, strings.Replace(validScenario, "dropRate: 0.05", "dropRate: 2", 1))
	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "dropRate") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLoadRejectsEmptyNodeImage(t *testing.T) {
	path := writeScenario(t, strings.Replace(validScenario, "image: test:latest", "image: \"\"", 1))
	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "nodes image") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func writeScenario(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "scenario.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

const validScenario = `name: test
world:
  width: 200
  height: 200
  tickMs: 50
network:
  subnet: 10.10.0.0/24
  range: 75
  delayMs: 20
  dropRate: 0.05
  bandwidthKbps: 1000
mobility:
  mode: random_walk
  chaos: 0.4
  speed: 6
nodes:
  count: 5
  image: test:latest`
