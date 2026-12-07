package docker

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/pkg/stdcopy"
	"github.com/shanth1/polygon/core/internal/domain"
)

var pingReplyPattern = regexp.MustCompile(`time=([0-9]+(?:\.[0-9]+)?) ms`)

type closerFunc func() error

func (f closerFunc) Close() error {
	return f()
}

func (r *Runtime) Ping(ctx context.Context, request domain.PingRequest) (<-chan domain.PingResult, error) {
	r.mu.Lock()
	node, ok := r.nodes[request.SourceID]
	if !r.running || !ok {
		r.mu.Unlock()
		return nil, errors.New("source node is not running")
	}
	pingCtx, cancel := context.WithCancel(r.ctx)
	r.pingSequence++
	pingID := r.pingSequence
	r.wg.Add(1)
	r.mu.Unlock()
	stop := context.AfterFunc(ctx, cancel)

	results := make(chan domain.PingResult)
	go func() {
		defer r.wg.Done()
		defer close(results)
		defer cancel()
		defer stop()
		delivered := 0
		for sequence := 0; sequence < request.Count; sequence++ {
			result, err := r.executePing(pingCtx, request, node.containerID, sequence, pingID)
			if err != nil {
				if pingCtx.Err() == nil {
					r.emitLog(request.SourceID, domain.LogKindOutput, "stderr", fmt.Sprintf("%s aborted: %v", pingPrefix(pingID, request), err))
				}
				return
			}
			if result.Delivered {
				delivered++
			}
			select {
			case results <- result:
			case <-pingCtx.Done():
				return
			}
		}
		stream := "stdout"
		if delivered != request.Count {
			stream = "stderr"
		}
		r.emitLog(request.SourceID, domain.LogKindSummary, stream, pingSummary(pingID, request, delivered))
	}()
	return results, nil
}

func (r *Runtime) executePing(ctx context.Context, request domain.PingRequest, containerID string, sequence int, pingID uint64) (domain.PingResult, error) {
	created, err := r.client.ContainerExecCreate(ctx, containerID, container.ExecOptions{
		Cmd:          pingCommand(request.TargetIP),
		AttachStdout: true,
		AttachStderr: true,
	})
	if err != nil {
		return domain.PingResult{}, fmt.Errorf("create ping exec: %w", err)
	}
	attached, err := r.client.ContainerExecAttach(ctx, created.ID, container.ExecAttachOptions{})
	if err != nil {
		return domain.PingResult{}, fmt.Errorf("attach ping exec: %w", err)
	}
	closer := closerFunc(func() error {
		attached.Close()
		return nil
	})
	streamID, err := r.registerStream(closer)
	if err != nil {
		return domain.PingResult{}, err
	}
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	_, copyErr := stdcopy.StdCopy(&stdout, &stderr, attached.Reader)
	attached.Close()
	r.unregisterStream(streamID)
	if copyErr != nil {
		return domain.PingResult{}, fmt.Errorf("read ping output: %w", copyErr)
	}
	inspected, err := r.client.ContainerExecInspect(ctx, created.ID)
	if err != nil {
		return domain.PingResult{}, fmt.Errorf("inspect ping exec: %w", err)
	}
	r.emitCommandOutput(request.SourceID, "stdout", stdout.String())
	r.emitCommandOutput(request.SourceID, "stderr", stderr.String())
	if ctx.Err() != nil {
		return domain.PingResult{}, ctx.Err()
	}
	result := domain.PingResult{
		Sequence:  sequence,
		Delivered: inspected.ExitCode == 0,
		DelayMs:   pingDelay(stdout.String()),
	}
	stream := "stderr"
	outcome := fmt.Sprintf("not delivered exitCode=%d", inspected.ExitCode)
	if result.Delivered {
		stream = "stdout"
		outcome = fmt.Sprintf("delivered rtt=%dms", result.DelayMs)
	}
	r.emitLog(request.SourceID, domain.LogKindResult, stream, fmt.Sprintf(
		"%s seq=%d/%d: %s",
		pingPrefix(pingID, request), sequence+1, request.Count, outcome,
	))
	return result, nil
}

func (r *Runtime) emitCommandOutput(nodeID domain.NodeID, stream, output string) {
	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		r.emitLog(nodeID, domain.LogKindOutput, stream, scanner.Text())
	}
}

func pingPrefix(pingID uint64, request domain.PingRequest) string {
	return fmt.Sprintf("PING #%d %s->%s (%s)", pingID, request.SourceID, request.TargetID, request.TargetIP)
}

func pingSummary(pingID uint64, request domain.PingRequest, delivered int) string {
	return fmt.Sprintf(
		"%s complete: sent=%d delivered=%d failed=%d",
		pingPrefix(pingID, request), request.Count, delivered, request.Count-delivered,
	)
}

func pingDelay(output string) int {
	match := pingReplyPattern.FindStringSubmatch(output)
	if len(match) != 2 {
		return 0
	}
	milliseconds, err := strconv.ParseFloat(match[1], 64)
	if err != nil {
		return 0
	}
	return int(math.Round(milliseconds))
}
