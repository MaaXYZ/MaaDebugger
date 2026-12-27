package httpapi

import (
	"net/http"
	"os"

	maa "github.com/MaaXYZ/maa-framework-go/v4"

	"github.com/MaaXYZ/MaaDebugger/internal/buildinfo"
	"github.com/MaaXYZ/MaaDebugger/internal/response"
	"github.com/MaaXYZ/MaaDebugger/internal/state"
)

func (r *router) registerInternal(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/internal/all", r.handleMaaDebuggerInfo)
	mux.HandleFunc("GET /api/internal/status", r.handleInfoStatus)
	mux.HandleFunc("GET /api/internal/framework/version", r.handleMaaFrameworkVersion)
	mux.HandleFunc("GET /api/internal/channel", r.handleChannel)
}

// handleMaaDebuggerInfo returns MaaDebugger's own build information.
//
// @Summary Get MaaDebugger build info
// @Description Returns the version, commit hash, and build time of the backend binary.
// @ID getMaaDebuggerInfo
// @Tags internal
// @Produce json
// @Success 200 {object} response.EnvelopeG[map[string]string]
// @Router /api/internal/all [get]
func (r *router) handleMaaDebuggerInfo(w http.ResponseWriter, _ *http.Request) {
	response.OK(w, map[string]string{
		"version":    buildinfo.Version,
		"commit_sha": buildinfo.CommitSHA,
		"build_time": buildinfo.BuildTime,
	})
}

// handleMaaFrameworkVersion returns the MaaFramework version.
//
// @Summary Get MaaFramework version
// @Description Returns the version string of the currently loaded MaaFramework.
// @ID getMaaFrameworkVersion
// @Tags internal
// @Produce json
// @Success 200 {object} response.EnvelopeG[string]
// @Router /api/internal/framework/version [get]
func (r *router) handleMaaFrameworkVersion(w http.ResponseWriter, _ *http.Request) {
	response.OK(w, maa.Version())
}

// handleChannel returns the release channel.
//
// @Summary Get release channel
// @Description Returns the MAADBG_CHANNEL environment variable, or an empty string when it is unset.
// @ID getReleaseChannel
// @Tags internal
// @Produce json
// @Success 200 {object} response.EnvelopeG[string]
// @Router /api/internal/channel [get]
func (r *router) handleChannel(w http.ResponseWriter, _ *http.Request) {
	response.OK(w, os.Getenv("MAADBG_CHANNEL"))
}

// handleInfoStatus returns the aggregate controller/resource/task/agent status.
//
// @Summary Get runtime status snapshot
// @Description Returns the controller, resource, task, and agent status fields. The server also broadcasts status.update over WebSocket when they change.
// @ID getRuntimeStatus
// @Tags internal
// @Produce json
// @Success 200 {object} response.EnvelopeG[state.Snapshot]
// @Router /api/internal/status [get]
func (r *router) handleInfoStatus(w http.ResponseWriter, _ *http.Request) {
	var snapshot state.Snapshot = r.deps.StatusStore.Get()
	response.OK(w, snapshot)
}
