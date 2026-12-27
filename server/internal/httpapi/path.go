package httpapi

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"github.com/MaaXYZ/MaaDebugger/internal/response"
)

func (r *router) registerPath(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/path/exists", r.handlePathExists)
}

type pathExistsRequest struct {
	Path string `json:"path" example:"/path/to/resource"`        // Path to check; relative paths resolve from the server process working directory.
	Type string `json:"type" example:"any" enums:"file,dir,any"` // Expected type. "any" or empty accepts files and directories.
}

type pathExistsResponse struct {
	Exists bool `json:"exists" example:"true"`
}

// handlePathExists checks whether a local path exists.
//
// @Summary Check whether a path exists
// @Description Returns data.exists=false with HTTP 200 when the path is missing or does not match the requested type. Returns HTTP 400 for invalid JSON, a missing path, an invalid type, or a stat error.
// @ID checkPathExists
// @Tags path
// @Accept json
// @Produce json
// @Param body body pathExistsRequest true "Path and expected type"
// @Success 200 {object} response.EnvelopeG[pathExistsResponse]
// @Failure 400 {object} response.Envelope
// @Router /api/path/exists [post]
func (r *router) handlePathExists(w http.ResponseWriter, req *http.Request) {
	var payload pathExistsRequest
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		response.Fail(w, http.StatusBadRequest, "invalid json body")
		return
	}

	path := strings.TrimSpace(payload.Path)
	if path == "" {
		response.Fail(w, http.StatusBadRequest, "path is required")
		return
	}

	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			response.OKWithMsg(w, pathExistsResponse{Exists: false}, "Path does not exist")
			return
		}
		response.Fail(w, http.StatusBadRequest, err.Error())
		return
	}

	switch payload.Type {
	case "file":
		if info.IsDir() {
			response.OKWithMsg(w, pathExistsResponse{Exists: false}, "Path is a directory, expected a file")
			return
		}
	case "dir":
		if !info.IsDir() {
			response.OKWithMsg(w, pathExistsResponse{Exists: false}, "Path is a file, expected a directory")
			return
		}
	case "", "any":
		// no type restriction
	default:
		response.Fail(w, http.StatusBadRequest, "invalid type, must be 'file' or 'dir'")
		return
	}

	response.OKWithMsg(w, pathExistsResponse{Exists: true}, "Path exists")
}
