package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/MaaXYZ/MaaDebugger/internal/maaservice"
	"github.com/MaaXYZ/MaaDebugger/internal/response"
	"github.com/MaaXYZ/MaaDebugger/internal/ws"
)

func (r *router) registerAgent(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/agent/connect", r.handleAgentConnect)
	mux.HandleFunc("POST /api/agent/disconnect", r.handleAgentDisconnect)
	mux.HandleFunc("GET /api/agent/list", r.handleAgentList)
}

type agentIdentifierRequest struct {
	Identifier string `json:"identifier" example:"my-agent"` // Agent identifier.
}

// handleAgentConnect connects an agent client.
//
// @Summary Connect agent
// @Description Starts and connects an agent client for the identifier. A resource must already be loaded. On success agent.update is broadcast over WebSocket; failures return 400.
// @ID connectAgent
// @Tags agent
// @Accept json
// @Produce json
// @Param body body agentIdentifierRequest true "Agent identifier"
// @Success 200 {object} response.Envelope "data is always null"
// @Failure 400 {object} response.Envelope
// @Router /api/agent/connect [post]
func (r *router) handleAgentConnect(w http.ResponseWriter, req *http.Request) {
	var payload agentIdentifierRequest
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

// handleAgentDisconnect disconnects an agent client.
//
// @Summary Disconnect agent
// @Description Disconnects the agent client for the identifier, if present, and broadcasts agent.update.
// @ID disconnectAgent
// @Tags agent
// @Accept json
// @Produce json
// @Param body body agentIdentifierRequest true "Agent identifier"
// @Success 200 {object} response.Envelope "data is always null"
// @Failure 400 {object} response.Envelope
// @Router /api/agent/disconnect [post]
func (r *router) handleAgentDisconnect(w http.ResponseWriter, req *http.Request) {
	var payload agentIdentifierRequest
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

// handleAgentList lists known agent clients.
//
// @Summary List agents
// @Description Returns all known agent clients and their connection status.
// @ID listAgents
// @Tags agent
// @Produce json
// @Success 200 {object} response.EnvelopeG[[]maaservice.AgentInfo]
// @Router /api/agent/list [get]
func (r *router) handleAgentList(w http.ResponseWriter, _ *http.Request) {
	var agents []maaservice.AgentInfo = r.deps.AgentService.List()
	response.OK(w, agents)
}
