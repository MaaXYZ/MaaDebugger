package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/MaaXYZ/MaaDebugger/internal/response"
	"github.com/MaaXYZ/MaaDebugger/internal/ws"
)

func (r *router) registerAgent(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/agent/connect", r.handleAgentConnect)
	mux.HandleFunc("POST /api/agent/disconnect", r.handleAgentDisconnect)
	mux.HandleFunc("GET /api/agent/list", r.handleAgentList)
}

func (r *router) handleAgentConnect(w http.ResponseWriter, req *http.Request) {
	var payload struct {
		Identifier string `json:"identifier"`
	}
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		response.Fail(w, http.StatusBadRequest, "invalid json body")
		return
	}
	if payload.Identifier == "" {
		response.Fail(w, http.StatusBadRequest, "identifier is required")
		return
	}

	agentLog.Info().Str("identifier", payload.Identifier).Msg("connect request")

	result := r.deps.AgentService.Connect(payload.Identifier)

	r.deps.Hub.BroadcastJSON(ws.Message{Type: "agent.update", Payload: r.deps.AgentService.List()})

	if !result.Success {
		agentLog.Warn().Str("identifier", payload.Identifier).Str("error", result.Error).Msg("connect failed")
		response.Fail(w, http.StatusBadRequest, result.Error)
		return
	}

	agentLog.Info().Str("identifier", payload.Identifier).Msg("connect succeeded")
	response.OK(w, nil)
}

func (r *router) handleAgentDisconnect(w http.ResponseWriter, req *http.Request) {
	var payload struct {
		Identifier string `json:"identifier"`
	}
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		response.Fail(w, http.StatusBadRequest, "invalid json body")
		return
	}
	if payload.Identifier == "" {
		response.Fail(w, http.StatusBadRequest, "identifier is required")
		return
	}

	agentLog.Info().Str("identifier", payload.Identifier).Msg("disconnect request")
	r.deps.AgentService.Disconnect(payload.Identifier)

	r.deps.Hub.BroadcastJSON(ws.Message{Type: "agent.update", Payload: r.deps.AgentService.List()})
	response.OK(w, nil)
}

func (r *router) handleAgentList(w http.ResponseWriter, _ *http.Request) {
	response.OK(w, r.deps.AgentService.List())
}
