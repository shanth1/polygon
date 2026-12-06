package mock

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/shanth1/polygon/core/internal/domain"
	"github.com/shanth1/polygon/core/internal/ports"
)

const logHistoryLimit = 500

type Runtime struct {
	mu           sync.RWMutex
	wg           sync.WaitGroup
	events       ports.EventSink
	nodes        map[domain.NodeID]domain.Node
	logs         map[domain.NodeID][]domain.LogLine
	ctx          context.Context
	cancel       context.CancelFunc
	running      bool
	pingSequence uint64
	rng          *rand.Rand
}

func NewRuntime(events ports.EventSink, seed int64) *Runtime {
	return &Runtime{
		events: events,
		nodes:  make(map[domain.NodeID]domain.Node),
		logs:   make(map[domain.NodeID][]domain.LogLine),
		rng:    rand.New(rand.NewSource(seed)),
	}
}

func (r *Runtime) Start(ctx context.Context, nodes []domain.Node, subnet string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.running {
		return errors.New("runtime is already running")
	}
	r.ctx, r.cancel = context.WithCancel(context.Background())
	r.nodes = make(map[domain.NodeID]domain.Node, len(nodes))
	r.logs = make(map[domain.NodeID][]domain.LogLine, len(nodes))
	r.pingSequence = 0
	for _, node := range nodes {
		r.nodes[node.ID] = node
		r.logs[node.ID] = nil
	}
	r.running = true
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
	r.mu.Unlock()
	r.wg.Wait()
	return nil
}

func (r *Runtime) Ping(ctx context.Context, request domain.PingRequest) (<-chan domain.PingResult, error) {
	r.mu.Lock()
	if !r.running {
		r.mu.Unlock()
		return nil, errors.New("runtime is not running")
	}
	if _, ok := r.nodes[request.SourceID]; !ok {
		r.mu.Unlock()
		return nil, errors.New("source node is not running")
	}
	pingCtx, cancel := context.WithCancel(r.ctx)
	stop := context.AfterFunc(ctx, cancel)
	r.pingSequence++
	pingID := r.pingSequence
	r.wg.Add(1)
	r.mu.Unlock()

	results := make(chan domain.PingResult)
	go func() {
		defer r.wg.Done()
		defer close(results)
		defer cancel()
		defer stop()
		r.emitLog(request.SourceID, "stdout", fmt.Sprintf(
			"PING #%d %s (%s) -> %s (%s): count=%d distance=%.1fu range=%.1fu loss=%.1f%%",
			pingID, request.SourceID, request.SourceIP, request.TargetID, request.TargetIP,
			request.Count, request.Link.Distance, request.Range, request.Link.Loss*100,
		))
		deliveredCount := 0
		droppedCount := 0
		unreachableCount := 0
		for sequence := 0; sequence < request.Count; sequence++ {
			delivered := request.Link.Reachable && r.randomFloat() >= request.Link.Loss
			if !sleep(pingCtx, time.Duration(request.Link.DelayMs)*time.Millisecond) {
				return
			}
			result := domain.PingResult{Sequence: sequence, Delivered: delivered, DelayMs: request.Link.DelayMs}
			select {
			case results <- result:
			case <-pingCtx.Done():
				return
			}
			prefix := fmt.Sprintf("PING #%d %s->%s seq=%d/%d", pingID, request.SourceID, request.TargetID, sequence+1, request.Count)
			if delivered {
				deliveredCount++
				r.emitLog(request.SourceID, "stdout", fmt.Sprintf("%s: delivered rtt=%dms", prefix, request.Link.DelayMs))
			} else if request.Link.Reachable {
				droppedCount++
				r.emitLog(request.SourceID, "stderr", fmt.Sprintf("%s: dropped by packet loss", prefix))
			} else {
				unreachableCount++
				r.emitLog(request.SourceID, "stderr", fmt.Sprintf(
					"%s: unreachable distance=%.1fu exceeds range=%.1fu",
					prefix, request.Link.Distance, request.Range,
				))
			}
		}
		stream := "stdout"
		if deliveredCount != request.Count {
			stream = "stderr"
		}
		r.emitLog(request.SourceID, stream, fmt.Sprintf(
			"PING #%d %s->%s complete: sent=%d delivered=%d dropped=%d unreachable=%d",
			pingID, request.SourceID, request.TargetID, request.Count, deliveredCount, droppedCount, unreachableCount,
		))
	}()
	return results, nil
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

func (r *Runtime) randomFloat() float64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.rng.Float64()
}

func (r *Runtime) emitLog(nodeID domain.NodeID, stream, line string) {
	entry := domain.LogLine{Timestamp: time.Now().UnixMilli(), Stream: stream, Line: line}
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
		Payload:   domain.LogEvent{NodeID: nodeID, Stream: stream, Line: line},
	})
}

func sleep(ctx context.Context, duration time.Duration) bool {
	if duration == 0 {
		select {
		case <-ctx.Done():
			return false
		default:
			return true
		}
	}
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-ctx.Done():
		return false
	}
}
