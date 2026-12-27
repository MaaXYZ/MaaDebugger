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
