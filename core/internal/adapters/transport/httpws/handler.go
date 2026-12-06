package httpws

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/shanth1/polygon/core/internal/app"
	"github.com/shanth1/polygon/core/internal/domain"
)

type Handler struct {
	service *app.SimulationService
	hub     *Hub
}

func NewHandler(service *app.SimulationService, hub *Hub) http.Handler {
	handler := &Handler{service: service, hub: hub}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/state", handler.state)
	mux.HandleFunc("POST /api/v1/simulation/start", handler.start)
	mux.HandleFunc("POST /api/v1/simulation/pause", handler.pause)
	mux.HandleFunc("POST /api/v1/simulation/reset", handler.reset)
	mux.HandleFunc("PATCH /api/v1/simulation/params", handler.params)
	mux.HandleFunc("POST /api/v1/nodes/{id}/ping", handler.ping)
	mux.HandleFunc("GET /api/v1/nodes/{id}/logs", handler.logs)
	mux.HandleFunc("GET /ws", handler.websocket)
	return mux
}

func (h *Handler) state(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, toStateDTO(h.service.State()))
}

func (h *Handler) start(w http.ResponseWriter, r *http.Request) {
	h.service.Start()
	writeJSON(w, http.StatusOK, statusDTO{Status: string(domain.SimulationRunning)})
}

func (h *Handler) pause(w http.ResponseWriter, r *http.Request) {
	h.service.Pause()
	writeJSON(w, http.StatusOK, statusDTO{Status: string(domain.SimulationPaused)})
}

func (h *Handler) reset(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Reset(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, statusDTO{Status: string(domain.SimulationPaused)})
}

func (h *Handler) params(w http.ResponseWriter, r *http.Request) {
	var patch paramsPatchDTO
	if !decodeJSON(w, r, &patch) {
		return
	}
	params, err := h.service.UpdateParams(toParamsUpdate(patch))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toParamsDTO(params))
}

func (h *Handler) ping(w http.ResponseWriter, r *http.Request) {
	var request pingDTO
	if !decodeJSON(w, r, &request) {
		return
	}
	if err := h.service.Ping(domain.NodeID(r.PathValue("id")), request.TargetIP, request.Count); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, startedDTO{Started: true})
}

func (h *Handler) logs(w http.ResponseWriter, r *http.Request) {
	nodeID := domain.NodeID(r.PathValue("id"))
	lines, err := h.service.Logs(nodeID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	result := logsDTO{NodeID: string(nodeID), Lines: make([]logLineDTO, len(lines))}
	for i, line := range lines {
		result.Lines[i] = logLineDTO{Timestamp: line.Timestamp, Kind: string(line.Kind), Stream: line.Stream, Line: line.Line}
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) websocket(w http.ResponseWriter, r *http.Request) {
	h.hub.Serve(w, r, domain.Event{Type: domain.EventSnapshot, Timestamp: time.Now().UnixMilli(), Payload: h.service.State()})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return false
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			err = errors.New("multiple JSON values are not supported")
		}
		writeError(w, http.StatusBadRequest, err)
		return false
	}
	return true
}

func writeServiceError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	if errors.Is(err, app.ErrInvalid) {
		status = http.StatusBadRequest
	}
	if errors.Is(err, app.ErrNotFound) {
		status = http.StatusNotFound
	}
	writeError(w, status, err)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, errorDTO{Error: err.Error()})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
