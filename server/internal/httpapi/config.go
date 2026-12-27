package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/MaaXYZ/MaaDebugger/internal/response"
)

func (r *router) registerConfig(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/config", r.handleConfigAll)
	mux.HandleFunc("GET /api/config/{key}", r.handleConfigGet)
	mux.HandleFunc("PUT /api/config/{key}", r.handleConfigSet)
	mux.HandleFunc("PUT /api/config", r.handleConfigMerge)
}

func (r *router) handleConfigAll(w http.ResponseWriter, _ *http.Request) {
	response.OK(w, r.deps.ConfigStore.GetAll())
}

func (r *router) handleConfigGet(w http.ResponseWriter, req *http.Request) {
	key := req.PathValue("key")

	v, ok := r.deps.ConfigStore.Get(key)
	if !ok {
		response.OK(w, nil)
		return
	}
	response.OK(w, v)
}

func (r *router) handleConfigSet(w http.ResponseWriter, req *http.Request) {
	key := req.PathValue("key")
	var payload json.RawMessage
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		response.Fail(w, http.StatusBadRequest, "invalid json body")
		return
	}

	var value any
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &value); err != nil {
			response.Fail(w, http.StatusBadRequest, "invalid json body")
			return
		}
	}

	r.deps.ConfigStore.Set(key, value)

	// 主动更新后端 cfg 值
	if key == "debugWorkspaceSettings" {
		if m, ok := value.(map[string]any); ok {
			if w, ok := m["watchResourceChange"].(bool); ok {
				r.deps.ResourceService.SetWatchEnabled(w)
			}
			if interval, ok := m["watchResourceChangeInterval"].(float64); ok {
				r.deps.ResourceService.SetWatchInterval(int(interval))
			}
		}
	}

	response.OK(w, nil)
}

func (r *router) handleConfigMerge(w http.ResponseWriter, req *http.Request) {
	var payload configMergePayload
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		response.Fail(w, http.StatusBadRequest, "invalid json body")
		return
	}

	entries := make(map[string]any, len(payload))
	for key, raw := range payload {
		if len(raw) == 0 {
			entries[key] = nil
			continue
		}
		var value any
		if err := json.Unmarshal(raw, &value); err != nil {
			response.Fail(w, http.StatusBadRequest, fmt.Sprintf("invalid json body at key %q", key))
			return
		}
		entries[key] = value
	}

	r.deps.ConfigStore.Merge(entries)

	if v, ok := entries["debugWorkspaceSettings"]; ok {
		if m, ok := v.(map[string]any); ok {
			if w, ok := m["watchResourceChange"].(bool); ok {
				r.deps.ResourceService.SetWatchEnabled(w)
			}
			if interval, ok := m["watchResourceChangeInterval"].(float64); ok {
				r.deps.ResourceService.SetWatchInterval(int(interval))
			}
		}
	}

	response.OK(w, nil)
}

type configMergePayload map[string]json.RawMessage
