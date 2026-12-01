package httpws

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/shanth1/polygon/core/internal/domain"
)

const clientBufferSize = 32

type Hub struct {
	mu      sync.Mutex
	wg      sync.WaitGroup
	clients map[*client]struct{}
	ctx     context.Context
	cancel  context.CancelFunc
}

type client struct {
	conn   *websocket.Conn
	send   chan []byte
	ctx    context.Context
	cancel context.CancelFunc
}

func NewHub() *Hub {
	ctx, cancel := context.WithCancel(context.Background())
	return &Hub{clients: make(map[*client]struct{}), ctx: ctx, cancel: cancel}
}

func (h *Hub) Publish(event domain.Event) {
	envelope, err := toEnvelopeDTO(event)
	if err != nil {
		return
	}
	data, err := json.Marshal(envelope)
	if err != nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for subscriber := range h.clients {
		select {
		case subscriber.send <- data:
		default:
		}
	}
}

func (h *Hub) Serve(w http.ResponseWriter, r *http.Request, initial domain.Event) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{"*"}})
	if err != nil {
		return
	}
	ctx, cancel := context.WithCancel(h.ctx)
	stop := context.AfterFunc(r.Context(), cancel)
	subscriber := &client{conn: conn, send: make(chan []byte, clientBufferSize), ctx: ctx, cancel: cancel}

	h.mu.Lock()
	h.clients[subscriber] = struct{}{}
	h.wg.Add(1)
	h.mu.Unlock()
	defer func() {
		stop()
		cancel()
		h.mu.Lock()
		delete(h.clients, subscriber)
		h.mu.Unlock()
		_ = conn.CloseNow()
		h.wg.Done()
	}()

	go h.writeLoop(subscriber)
	envelope, err := toEnvelopeDTO(initial)
	if err == nil {
		if data, err := json.Marshal(envelope); err == nil {
			select {
			case subscriber.send <- data:
			case <-ctx.Done():
				return
			}
		}
	}
	for {
		if _, _, err := conn.Read(ctx); err != nil {
			return
		}
	}
}

func (h *Hub) Close() {
	h.cancel()
	h.mu.Lock()
	for subscriber := range h.clients {
		subscriber.cancel()
		_ = subscriber.conn.CloseNow()
	}
	h.mu.Unlock()
	h.wg.Wait()
}

func (h *Hub) writeLoop(subscriber *client) {
	for {
		select {
		case data := <-subscriber.send:
			ctx, cancel := context.WithTimeout(subscriber.ctx, 5*time.Second)
			err := subscriber.conn.Write(ctx, websocket.MessageText, data)
			cancel()
			if err != nil {
				subscriber.cancel()
				_ = subscriber.conn.CloseNow()
				return
			}
		case <-subscriber.ctx.Done():
			return
		}
	}
}
