package httpws

import (
	"fmt"

	"github.com/shanth1/polygon/core/internal/app"
	"github.com/shanth1/polygon/core/internal/domain"
)

type vec3DTO struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

type paramsDTO struct {
	Chaos         float64 `json:"chaos"`
	Speed         float64 `json:"speed"`
	Range         float64 `json:"range"`
	DelayMs       int     `json:"delayMs"`
	DropRate      float64 `json:"dropRate"`
	BandwidthKbps int     `json:"bandwidthKbps"`
}

type paramsPatchDTO struct {
	Chaos         *float64 `json:"chaos"`
	Speed         *float64 `json:"speed"`
	Range         *float64 `json:"range"`
	DelayMs       *int     `json:"delayMs"`
	DropRate      *float64 `json:"dropRate"`
	BandwidthKbps *int     `json:"bandwidthKbps"`
}

type nodeDTO struct {
	ID     string  `json:"id"`
	IP     string  `json:"ip"`
	Pos    vec3DTO `json:"pos"`
	Status string  `json:"status"`
}

type linkDTO struct {
	From      string  `json:"from"`
	To        string  `json:"to"`
	Distance  float64 `json:"distance"`
	Reachable bool    `json:"reachable"`
	SpeedKbps int     `json:"speedKbps"`
	DelayMs   int     `json:"delayMs"`
	Loss      float64 `json:"loss"`
}

type stateDTO struct {
	Status string    `json:"status"`
	World  worldDTO  `json:"world"`
	Params paramsDTO `json:"params"`
	Nodes  []nodeDTO `json:"nodes"`
	Links  []linkDTO `json:"links"`
}

type worldDTO struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

type statusDTO struct {
	Status string `json:"status"`
}

type packetDTO struct {
	From      string `json:"from"`
	To        string `json:"to"`
	Protocol  string `json:"protocol"`
	SizeBytes int    `json:"sizeBytes"`
	Delivered bool   `json:"delivered"`
	DelayMs   int    `json:"delayMs"`
}

type logDTO struct {
	NodeID string `json:"nodeId"`
	Kind   string `json:"kind"`
	Stream string `json:"stream"`
	Line   string `json:"line"`
}

type logLineDTO struct {
	Timestamp int64  `json:"timestamp"`
	Kind      string `json:"kind"`
	Stream    string `json:"stream"`
	Line      string `json:"line"`
}

type logsDTO struct {
	NodeID string       `json:"nodeId"`
	Lines  []logLineDTO `json:"lines"`
}

type pingDTO struct {
	TargetIP string `json:"targetIp"`
	Count    int    `json:"count"`
}

type startedDTO struct {
	Started bool `json:"started"`
}

type envelopeDTO struct {
	Type      string `json:"type"`
	Timestamp int64  `json:"timestamp"`
	Payload   any    `json:"payload"`
}

type errorDTO struct {
	Error string `json:"error"`
}

func toStateDTO(state domain.State) stateDTO {
	result := stateDTO{
		Status: string(state.Status),
		World:  worldDTO{Width: state.World.Width, Height: state.World.Height},
		Params: toParamsDTO(state.Params),
		Nodes:  make([]nodeDTO, len(state.Nodes)),
		Links:  make([]linkDTO, len(state.Links)),
	}
	for i, node := range state.Nodes {
		result.Nodes[i] = nodeDTO{
			ID:     string(node.ID),
			IP:     node.IP,
			Pos:    vec3DTO{X: node.Pos.X, Y: node.Pos.Y, Z: node.Pos.Z},
			Status: string(node.Status),
		}
	}
	for i, link := range state.Links {
		result.Links[i] = linkDTO{
			From:      string(link.From),
			To:        string(link.To),
			Distance:  link.Distance,
			Reachable: link.Reachable,
			SpeedKbps: link.SpeedKbps,
			DelayMs:   link.DelayMs,
			Loss:      link.Loss,
		}
	}
	return result
}

func toParamsDTO(params domain.SimulationParams) paramsDTO {
	return paramsDTO{
		Chaos:         params.Chaos,
		Speed:         params.Speed,
		Range:         params.Range,
		DelayMs:       params.DelayMs,
		DropRate:      params.DropRate,
		BandwidthKbps: params.BandwidthKbps,
	}
}

func toParamsUpdate(patch paramsPatchDTO) app.ParamsUpdate {
	return app.ParamsUpdate{
		Chaos:         patch.Chaos,
		Speed:         patch.Speed,
		Range:         patch.Range,
		DelayMs:       patch.DelayMs,
		DropRate:      patch.DropRate,
		BandwidthKbps: patch.BandwidthKbps,
	}
}

func toEnvelopeDTO(event domain.Event) (envelopeDTO, error) {
	envelope := envelopeDTO{Type: string(event.Type), Timestamp: event.Timestamp}
	switch event.Type {
	case domain.EventSnapshot:
		payload, ok := event.Payload.(domain.State)
		if !ok {
			return envelopeDTO{}, fmt.Errorf("invalid snapshot payload %T", event.Payload)
		}
		envelope.Payload = toStateDTO(payload)
	case domain.EventPacket:
		payload, ok := event.Payload.(domain.PacketEvent)
		if !ok {
			return envelopeDTO{}, fmt.Errorf("invalid packet payload %T", event.Payload)
		}
		envelope.Payload = packetDTO{
			From:      string(payload.From),
			To:        string(payload.To),
			Protocol:  payload.Protocol,
			SizeBytes: payload.SizeBytes,
			Delivered: payload.Delivered,
			DelayMs:   payload.DelayMs,
		}
	case domain.EventLog:
		payload, ok := event.Payload.(domain.LogEvent)
		if !ok {
			return envelopeDTO{}, fmt.Errorf("invalid log payload %T", event.Payload)
		}
		envelope.Payload = logDTO{NodeID: string(payload.NodeID), Kind: string(payload.Kind), Stream: payload.Stream, Line: payload.Line}
	case domain.EventStatus:
		payload, ok := event.Payload.(domain.StatusEvent)
		if !ok {
			return envelopeDTO{}, fmt.Errorf("invalid status payload %T", event.Payload)
		}
		envelope.Payload = statusDTO{Status: string(payload.Status)}
	default:
		return envelopeDTO{}, fmt.Errorf("unknown event type %q", event.Type)
	}
	return envelope, nil
}
