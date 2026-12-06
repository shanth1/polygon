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

const clientEventBufferSize = 128

type Hub struct {
	mu      sync.Mutex
	wg      sync.WaitGroup
	clients map[*client]struct{}
	ctx     context.Context
	cancel  context.CancelFunc
}

type client struct {
	conn      *websocket.Conn
	events    chan []byte
	snapshots chan []byte
	ctx       context.Context
	cancel    context.CancelFunc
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
		if event.Type == domain.EventSnapshot {
			select {
			case subscriber.snapshots <- data:
			default:
				select {
				case <-subscriber.snapshots:
				default:
				}
				select {
				case subscriber.snapshots <- data:
				case <-subscriber.ctx.Done():
				default:
				}
			}
			continue
		}
		select {
		case subscriber.events <- data:
		case <-subscriber.ctx.Done():
		default:
			subscriber.cancel()
			_ = subscriber.conn.CloseNow()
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
	subscriber := &client{
		conn:      conn,
		events:    make(chan []byte, clientEventBufferSize),
		snapshots: make(chan []byte, 1),
		ctx:       ctx,
		cancel:    cancel,
	}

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

	var initialData []byte
	envelope, err := toEnvelopeDTO(initial)
	if err == nil {
		initialData, _ = json.Marshal(envelope)
	}
	go h.writeLoop(subscriber, initialData)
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

func (h *Hub) writeLoop(subscriber *client, initial []byte) {
	if initial != nil && !h.write(subscriber, initial) {
		return
	}
	for {
		select {
		case data := <-subscriber.events:
			if !h.write(subscriber, data) {
				return
			}
			continue
		default:
		}
		select {
		case data := <-subscriber.events:
			if !h.write(subscriber, data) {
				return
			}
		case data := <-subscriber.snapshots:
			if !h.write(subscriber, data) {
				return
			}
		case <-subscriber.ctx.Done():
			return
		}
	}
}

func (h *Hub) write(subscriber *client, data []byte) bool {
	ctx, cancel := context.WithTimeout(subscriber.ctx, 5*time.Second)
	defer cancel()
	if err := subscriber.conn.Write(ctx, websocket.MessageText, data); err != nil {
		subscriber.cancel()
		_ = subscriber.conn.CloseNow()
		return false
	}
	return true
}
