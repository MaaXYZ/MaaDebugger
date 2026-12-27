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

// configMap is the JSON object returned by GET /api/config.
type configMap map[string]any

// handleConfigAll returns all persisted configuration.
//
// @Summary Get all configuration
// @Description Returns every configuration key and value. Values can be any JSON type.
// @ID getAllConfig
// @Tags config
// @Produce json
// @Success 200 {object} response.EnvelopeG[configMap]
// @Router /api/config [get]
func (r *router) handleConfigAll(w http.ResponseWriter, _ *http.Request) {
	response.OK(w, r.deps.ConfigStore.GetAll())
}

// handleConfigGet reads a single configuration key.
//
// @Summary Get one configuration value
// @Description Returns the value for the requested key. If the key does not exist, data is null.
// @ID getConfig
// @Tags config
// @Produce json
// @Param key path string true "Configuration key"
// @Success 200 {object} response.Envelope "data is any JSON value or null"
// @Router /api/config/{key} [get]
func (r *router) handleConfigGet(w http.ResponseWriter, req *http.Request) {
	key := req.PathValue("key")

	v, ok := r.deps.ConfigStore.Get(key)
	if !ok {
		response.OK(w, nil)
		return
	}
	response.OK(w, v)
}

// handleConfigSet sets a single configuration key.
//
// @Summary Set one configuration value
// @Description Overwrites the requested key with any JSON value from the request body and persists it asynchronously. Changing locale immediately affects /api/system/locale; changing debugWorkspaceSettings immediately updates resource watching.
// @ID setConfig
// @Tags config
// @Accept json
// @Produce json
// @Param key path string true "Configuration key"
// @Param body body any true "Any JSON configuration value"
// @Success 200 {object} response.Envelope "data is always null"
// @Failure 400 {object} response.Envelope
// @Router /api/config/{key} [put]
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

// handleConfigMerge merges multiple configuration entries.
//
// @Summary Merge configuration entries
// @Description The request body maps keys to arbitrary JSON values. Every entry is merged into the persisted configuration; a null value clears the corresponding key.
// @ID mergeConfig
// @Tags config
// @Accept json
// @Produce json
// @Param body body object true "Configuration key-value mapping"
// @Success 200 {object} response.Envelope "data is always null"
// @Failure 400 {object} response.Envelope
// @Router /api/config [put]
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
