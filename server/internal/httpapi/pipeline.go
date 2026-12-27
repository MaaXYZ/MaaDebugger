package httpapi

import (
	"net/http"

	"github.com/MaaXYZ/MaaDebugger/internal/response"
)

func (r *router) registerPipeline(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/pipeline/start", r.handlePipelineCheckerStart)
	mux.HandleFunc("POST /api/pipeline/stop", r.handlePipelineCheckerStop)
	mux.HandleFunc("POST /api/pipeline/check", r.handlePipelineCheckerCheck)
	mux.HandleFunc("GET /api/pipeline/result", r.handlePipelineCheckerGet)
}

func (r *router) handlePipelineCheckerStart(w http.ResponseWriter, _ *http.Request) {
	r.deps.ResourceService.StartPipelineCheck()
	response.OK(w, nil)
}

func (r *router) handlePipelineCheckerStop(w http.ResponseWriter, _ *http.Request) {
	r.deps.ResourceService.StopPipelineCheck()
	response.OK(w, nil)
}

type pipelineAddPathRequest struct {
	Paths []string `json:"paths"`
}

func (r *router) handlePipelineCheckerGet(w http.ResponseWriter, _ *http.Request) {
	result := r.deps.ResourceService.PipelineChecker.GetResult()
	response.OK(w, result)
}

func (r *router) handlePipelineCheckerCheck(w http.ResponseWriter, _ *http.Request) {
	result := r.deps.ResourceService.PipelineChecker.CheckOnce()
	response.OK(w, result)
}
