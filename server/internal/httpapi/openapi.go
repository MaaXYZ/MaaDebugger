package httpapi

import (
	"net/http"

	"github.com/MaaXYZ/MaaDebugger/internal/apidocs"
)

func (r *router) registerOpenAPI(mux *http.ServeMux) {
	mux.HandleFunc("GET /openapi.json", r.handleOpenAPI)
}

// handleOpenAPI serves the generated OpenAPI document.
//
// @Summary Get OpenAPI document
// @Description Returns the generated OpenAPI 3.1.0 document for this service. The same document is also available as a file in server/internal/apidocs/openapi.json.
// @ID getOpenAPISpec
// @Tags meta
// @Produce json
// @Success 200 {object} object "OpenAPI 3.1.0 document"
// @Router /openapi.json [get]
func (r *router) handleOpenAPI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(apidocs.Spec)
}
