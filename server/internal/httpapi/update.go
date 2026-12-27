package httpapi

import (
	"net/http"
	"strconv"

	"github.com/MaaXYZ/MaaDebugger/internal/buildinfo"
	"github.com/MaaXYZ/MaaDebugger/internal/response"
	"github.com/MaaXYZ/MaaDebugger/internal/updater"
)

func (r *router) registerUpdate(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/update/check", r.handleCheckUpdate)
}

// handleCheckUpdate checks for a newer release.
//
// @Summary Check for updates
// @Description Checks the configured release channel for a newer version. The showPre query parameter overrides the persisted updateSettings.showPreRelease setting.
// @ID checkForUpdate
// @Tags update
// @Produce json
// @Param showPre query boolean false "Whether to include pre-releases; defaults to the persisted setting"
// @Success 200 {object} response.EnvelopeG[updater.CheckResult]
// @Failure 400 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/update/check [get]
func (r *router) handleCheckUpdate(w http.ResponseWriter, req *http.Request) {
	showPre := updater.LoadIncludePreRelease(r.deps.ConfigStore)
	if raw := req.URL.Query().Get("showPre"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			response.Fail(w, http.StatusBadRequest, "invalid showPre query parameter")
			return
		}
		showPre = parsed
	}

	result, err := updater.CheckUpdate(updater.CheckOptions{
		Nightly:           updater.IsNightlyBuild(r.deps.Channel, buildinfo.Version),
		IncludePreRelease: showPre,
	})
	if err != nil {
		httpLog.Error().Err(err).Msg("check update failed")
		response.Fail(w, http.StatusInternalServerError, "check update failed: "+err.Error())
		return
	}

	response.OK(w, result)
}
