package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/MaaXYZ/MaaDebugger/internal/response"
	"github.com/MaaXYZ/MaaDebugger/internal/ws"
)

func (r *router) registerResource(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/resource/load", r.handleResourceLoad)
}

func (r *router) handleResourceLoad(w http.ResponseWriter, req *http.Request) {
	var payload struct {
		Paths []string `json:"paths"`
	}
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		resourceLog.Warn().Err(err).Msg("load request: invalid json body")
		response.Fail(w, http.StatusBadRequest, "invalid json body")
		return
	}
	if len(payload.Paths) == 0 {
		resourceLog.Warn().Msg("load request: no paths provided")
		response.Fail(w, http.StatusBadRequest, "No resource paths provided")
		return
	}

	resourceLog.Info().Strs("paths", payload.Paths).Msg("load request")

	// 设置 loading 状态并广播
	r.deps.StatusStore.SetResource("loading")
	r.deps.Hub.BroadcastJSON(ws.Message{Type: "status.update", Payload: r.deps.StatusStore.Get()})

	result := r.deps.ResourceService.LoadBundles(payload.Paths)

	if result.Success {
		r.deps.StatusStore.SetResource("loaded")
		resourceLog.Info().Str("status", "loaded").Msg("load succeeded")
	} else {
		r.deps.StatusStore.SetResource("failed")
		resourceLog.Warn().Str("status", "failed").Str("failed_path", result.FailedPath).Msg("load failed")
	}
	r.deps.Hub.BroadcastJSON(ws.Message{Type: "status.update", Payload: r.deps.StatusStore.Get()})

	if !result.Success {
		response.Fail(w, http.StatusBadRequest, fmt.Sprintf("Failed to load resource: %s", result.FailedPath))
		return
	}

	response.OK(w, nil)
}
