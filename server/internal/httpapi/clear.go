package httpapi

import (
	"net/http"

	"github.com/MaaXYZ/MaaDebugger/internal/response"
)

func (r *router) registerClear(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/clear/cache", r.handleClearCache)
}

// --- Clear ---
func (r *router) handleClearCache(w http.ResponseWriter, req *http.Request) {
	r.deps.TaskerService.ClearTaskImages()
	r.deps.TaskerService.ClearCache()
	response.OK(w, nil)
}
