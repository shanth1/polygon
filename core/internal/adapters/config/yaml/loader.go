package yaml

import (
	"errors"
	"fmt"
	"io"
	"net/netip"
	"os"
	"strings"

	"github.com/shanth1/polygon/core/internal/domain"
	yamlv3 "gopkg.in/yaml.v3"
)

type document struct {
	Name     string   `yaml:"name"`
	World    world    `yaml:"world"`
	Network  network  `yaml:"network"`
	Mobility mobility `yaml:"mobility"`
	Nodes    nodes    `yaml:"nodes"`
}

type world struct {
	Width  float64 `yaml:"width"`
	Height float64 `yaml:"height"`
	TickMs int     `yaml:"tickMs"`
}

type network struct {
	Subnet        string  `yaml:"subnet"`
	Range         float64 `yaml:"range"`
	DelayMs       int     `yaml:"delayMs"`
	DropRate      float64 `yaml:"dropRate"`
	BandwidthKbps int     `yaml:"bandwidthKbps"`
}

type mobility struct {
	Mode  string  `yaml:"mode"`
	Chaos float64 `yaml:"chaos"`
	Speed float64 `yaml:"speed"`
}

type nodes struct {
	Count int    `yaml:"count"`
	Image string `yaml:"image"`
}

func Load(path string) (domain.Scenario, error) {
	file, err := os.Open(path)
	if err != nil {
		return domain.Scenario{}, fmt.Errorf("open scenario: %w", err)
	}
	defer file.Close()

	var input document
	decoder := yamlv3.NewDecoder(file)
	decoder.KnownFields(true)
	if err := decoder.Decode(&input); err != nil {
		return domain.Scenario{}, fmt.Errorf("decode scenario: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			err = errors.New("multiple documents are not supported")
		}
		return domain.Scenario{}, fmt.Errorf("decode scenario: %w", err)
	}

	scenario := domain.Scenario{
		Name: input.Name,
		World: domain.WorldConfig{
			Width:  input.World.Width,
			Height: input.World.Height,
			TickMs: input.World.TickMs,
		},
		Network: domain.NetworkConfig{
			Subnet:        input.Network.Subnet,
			Range:         input.Network.Range,
			DelayMs:       input.Network.DelayMs,
			DropRate:      input.Network.DropRate,
			BandwidthKbps: input.Network.BandwidthKbps,
		},
		Mobility: domain.MobilityConfig{
			Mode:  input.Mobility.Mode,
			Chaos: input.Mobility.Chaos,
			Speed: input.Mobility.Speed,
		},
		Nodes: domain.NodesConfig{
			Count: input.Nodes.Count,
			Image: input.Nodes.Image,
		},
	}
	if err := validate(scenario); err != nil {
		return domain.Scenario{}, fmt.Errorf("validate scenario: %w", err)
	}
	return scenario, nil
}

func validate(scenario domain.Scenario) error {
	if scenario.World.Width <= 0 || scenario.World.Height <= 0 {
		return errors.New("world dimensions must be positive")
	}
	if scenario.World.TickMs <= 0 {
		return errors.New("world tickMs must be positive")
	}
	if _, err := netip.ParsePrefix(scenario.Network.Subnet); err != nil {
		return fmt.Errorf("invalid network subnet: %w", err)
	}
	if scenario.Network.Range <= 0 {
		return errors.New("network range must be positive")
	}
	if scenario.Network.DelayMs < 0 {
		return errors.New("network delayMs cannot be negative")
	}
	if scenario.Network.DropRate < 0 || scenario.Network.DropRate > 1 {
		return errors.New("network dropRate must be between 0 and 1")
	}
	if scenario.Network.BandwidthKbps <= 0 {
		return errors.New("network bandwidthKbps must be positive")
	}
	if scenario.Mobility.Mode != "random_walk" {
		return errors.New("mobility mode must be random_walk")
	}
	if scenario.Mobility.Chaos < 0 || scenario.Mobility.Chaos > 1 {
		return errors.New("mobility chaos must be between 0 and 1")
	}
	if scenario.Mobility.Speed < 0 {
		return errors.New("mobility speed cannot be negative")
	}
	if scenario.Nodes.Count < 3 || scenario.Nodes.Count > 10 {
		return errors.New("nodes count must be between 3 and 10")
	}
	if strings.TrimSpace(scenario.Nodes.Image) == "" {
		return errors.New("nodes image is required")
	}
	return nil
}
