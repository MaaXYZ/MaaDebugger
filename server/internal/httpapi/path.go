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

func (r *router) handlePathExists(w http.ResponseWriter, req *http.Request) {
	var payload struct {
		Path string `json:"path"`
		Type string `json:"type"`
	}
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
			response.OKWithMsg(w, map[string]bool{"exists": false}, "Path does not exist")
			return
		}
		response.Fail(w, http.StatusBadRequest, err.Error())
		return
	}

	switch payload.Type {
	case "file":
		if info.IsDir() {
			response.OKWithMsg(w, map[string]bool{"exists": false}, "Path is a directory, expected a file")
			return
		}
	case "dir":
		if !info.IsDir() {
			response.OKWithMsg(w, map[string]bool{"exists": false}, "Path is a file, expected a directory")
			return
		}
	case "", "any":
		// no type restriction
	default:
		response.Fail(w, http.StatusBadRequest, "invalid type, must be 'file' or 'dir'")
		return
	}

	response.OKWithMsg(w, map[string]bool{"exists": true}, "Path exists")
}
