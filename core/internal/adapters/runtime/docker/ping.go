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
			result, err := r.executePing(pingCtx, request, node.containerID, sequence)
			if err != nil {
				if pingCtx.Err() == nil {
					r.emitLog(request.SourceID, domain.LogKindSummary, "stderr", "PING failed: "+err.Error())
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
		r.emitLog(request.SourceID, domain.LogKindSummary, stream, pingSummary(request, delivered))
	}()
	return results, nil
}

func (r *Runtime) executePing(ctx context.Context, request domain.PingRequest, containerID string, sequence int) (domain.PingResult, error) {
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
	return domain.PingResult{
		Sequence:  sequence,
		Delivered: inspected.ExitCode == 0,
		DelayMs:   pingDelay(stdout.String()),
	}, nil
}

func (r *Runtime) emitCommandOutput(nodeID domain.NodeID, stream, output string) {
	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		r.emitLog(nodeID, domain.LogKindResult, stream, scanner.Text())
	}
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
