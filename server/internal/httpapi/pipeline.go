package httpapi

import (
	"net/http"

	"github.com/MaaXYZ/MaaDebugger/internal/maaservice"
	"github.com/MaaXYZ/MaaDebugger/internal/response"
)

func (r *router) registerPipeline(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/pipeline/start", r.handlePipelineCheckerStart)
	mux.HandleFunc("POST /api/pipeline/stop", r.handlePipelineCheckerStop)
	mux.HandleFunc("POST /api/pipeline/check", r.handlePipelineCheckerCheck)
	mux.HandleFunc("GET /api/pipeline/result", r.handlePipelineCheckerGet)
}

// handlePipelineCheckerStart enables continuous pipeline checking.
//
// @Summary Start pipeline checker
// @Description Enables continuous pipeline checks and resource file watching. Check results are cached for GET /api/pipeline/result.
// @ID startPipelineChecker
// @Tags pipeline
// @Produce json
// @Success 200 {object} response.Envelope "data is always null"
// @Router /api/pipeline/start [post]
func (r *router) handlePipelineCheckerStart(w http.ResponseWriter, _ *http.Request) {
	r.deps.ResourceService.StartPipelineCheck()
	response.OK(w, nil)
}

// handlePipelineCheckerStop disables continuous pipeline checking.
//
// @Summary Stop pipeline checker
// @Description Stops continuous pipeline checks and resource file watching. The last cached result remains available.
// @ID stopPipelineChecker
// @Tags pipeline
// @Produce json
// @Success 200 {object} response.Envelope "data is always null"
// @Router /api/pipeline/stop [post]
func (r *router) handlePipelineCheckerStop(w http.ResponseWriter, _ *http.Request) {
	r.deps.ResourceService.StopPipelineCheck()
	response.OK(w, nil)
}

type pipelineAddPathRequest struct {
	Paths []string `json:"paths"`
}

// handlePipelineCheckerGet returns the latest cached pipeline diagnostics.
//
// @Summary Get cached pipeline diagnostics
// @Description Returns the most recent pipeline check results. The list is empty when no check has run or nothing was reported.
// @ID getPipelineCheckerResult
// @Tags pipeline
// @Produce json
// @Success 200 {object} response.EnvelopeG[[]maaservice.CheckResponse]
// @Router /api/pipeline/result [get]
func (r *router) handlePipelineCheckerGet(w http.ResponseWriter, _ *http.Request) {
	var result []maaservice.CheckResponse = r.deps.ResourceService.PipelineChecker.GetResult()
	response.OK(w, result)
}

// handlePipelineCheckerCheck runs a pipeline check immediately.
//
// @Summary Run pipeline check now
// @Description Synchronously checks the currently watched pipeline paths and returns the diagnostics. Does not require the continuous checker to be started.
// @ID checkPipelineNow
// @Tags pipeline
// @Produce json
// @Success 200 {object} response.EnvelopeG[[]maaservice.CheckResponse]
// @Router /api/pipeline/check [post]
func (r *router) handlePipelineCheckerCheck(w http.ResponseWriter, _ *http.Request) {
	var result []maaservice.CheckResponse = r.deps.ResourceService.PipelineChecker.CheckOnce()
	response.OK(w, result)
}
