package httpapi

import (
	"net/http"

	"github.com/MaaXYZ/MaaDebugger/internal/response"
)

func (r *router) registerClear(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/clear/cache", r.handleClearCache)
}

// --- Clear ---
// handleClearCache clears runtime task caches.
//
// @Summary Clear caches
// @Description Clears cached task images and the tasker cache.
// @ID clearCache
// @Tags maintenance
// @Produce json
// @Success 200 {object} response.Envelope "data is always null"
// @Router /api/clear/cache [post]
func (r *router) handleClearCache(w http.ResponseWriter, req *http.Request) {
	r.deps.TaskerService.ClearTaskImages()
	r.deps.TaskerService.ClearCache()
	response.OK(w, nil)
}
