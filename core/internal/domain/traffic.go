package domain

type MediumType string

const MediumEthernet MediumType = "ethernet"

type Frame struct {
	SenderID   NodeID
	MediumType MediumType
	Payload    []byte
	Meta       map[string]string
}

type PacketEvent struct {
	From      NodeID
	To        NodeID
	Protocol  string
	SizeBytes int
	Delivered bool
	DelayMs   int
}

type LogKind string

const (
	LogKindOutput  LogKind = "output"
	LogKindResult  LogKind = "result"
	LogKindSummary LogKind = "summary"
)

type LogLine struct {
	Timestamp int64
	Kind      LogKind
	Stream    string
	Line      string
}

type LogEvent struct {
	NodeID NodeID
	Kind   LogKind
	Stream string
	Line   string
}

type EventType string

const (
	EventSnapshot EventType = "snapshot"
	EventPacket   EventType = "packet"
	EventLog      EventType = "log"
	EventStatus   EventType = "status"
)

type Event struct {
	Type      EventType
	Timestamp int64
	Payload   any
}

type PingRequest struct {
	SourceID NodeID
	TargetID NodeID
	TargetIP string
	Count    int
	Range    float64
	Link     LinkState
}

type PingResult struct {
	Sequence  int
	Delivered bool
	DelayMs   int
}
