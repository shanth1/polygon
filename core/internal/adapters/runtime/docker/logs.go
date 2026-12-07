package docker

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/pkg/stdcopy"
	"github.com/shanth1/polygon/core/internal/domain"
)

const maxLogLineBytes = 64 * 1024

type lineWriter struct {
	pending []byte
	emit    func(string)
}

func (w *lineWriter) Write(p []byte) (int, error) {
	w.pending = append(w.pending, p...)
	for {
		newline := bytes.IndexByte(w.pending, '\n')
		if newline < 0 {
			break
		}
		line := strings.TrimSuffix(string(w.pending[:newline]), "\r")
		w.emit(line)
		w.pending = w.pending[newline+1:]
	}
	if len(w.pending) > maxLogLineBytes {
		w.emit(string(w.pending))
		w.pending = nil
	}
	return len(p), nil
}

func (w *lineWriter) Close() {
	if len(w.pending) > 0 {
		w.emit(string(w.pending))
		w.pending = nil
	}
}

func (r *Runtime) followLogs(nodeID domain.NodeID, containerID string) error {
	stream, err := r.client.ContainerLogs(r.ctx, containerID, container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     true,
	})
	if err != nil {
		return fmt.Errorf("open container logs: %w", err)
	}
	streamID, err := r.registerStream(stream)
	if err != nil {
		return err
	}
	r.wg.Add(1)
	go func() {
		defer r.wg.Done()
		defer stream.Close()
		defer r.unregisterStream(streamID)
		stdout := &lineWriter{emit: func(line string) {
			r.emitLog(nodeID, domain.LogKindOutput, "stdout", line)
		}}
		stderr := &lineWriter{emit: func(line string) {
			r.emitLog(nodeID, domain.LogKindOutput, "stderr", line)
		}}
		defer stdout.Close()
		defer stderr.Close()
		if _, err := stdcopy.StdCopy(stdout, stderr, stream); err != nil && r.ctx.Err() == nil && !errors.Is(err, io.EOF) {
			r.emitLog(nodeID, domain.LogKindOutput, "stderr", "read container logs: "+err.Error())
		}
	}()
	return nil
}
