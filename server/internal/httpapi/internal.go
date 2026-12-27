package httpapi

import (
	"net/http"
	"os"

	maa "github.com/MaaXYZ/maa-framework-go/v4"

	"github.com/MaaXYZ/MaaDebugger/internal/buildinfo"
	"github.com/MaaXYZ/MaaDebugger/internal/response"
)

func (r *router) registerInternal(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/internal/all", r.handleMaaDebuggerInfo)
	mux.HandleFunc("GET /api/internal/status", r.handleInfoStatus)
	mux.HandleFunc("GET /api/internal/framework/version", r.handleMaaFrameworkVersion)
	mux.HandleFunc("GET /api/internal/channel", r.handleChannel)
}

func (r *router) handleMaaDebuggerInfo(w http.ResponseWriter, _ *http.Request) {
	response.OK(w, map[string]string{
		"version":    buildinfo.Version,
		"commit_sha": buildinfo.CommitSHA,
		"build_time": buildinfo.BuildTime,
	})
}

func (r *router) handleMaaFrameworkVersion(w http.ResponseWriter, _ *http.Request) {
	response.OK(w, maa.Version())
}

func (r *router) handleChannel(w http.ResponseWriter, _ *http.Request) {
	response.OK(w, os.Getenv("MAADBG_CHANNEL"))
}

func (r *router) handleInfoStatus(w http.ResponseWriter, _ *http.Request) {
	response.OK(w, r.deps.StatusStore.Get())
}
