package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/MaaXYZ/MaaDebugger/internal/maaservice"
	"github.com/MaaXYZ/MaaDebugger/internal/response"
)

func (r *router) registerScreenshot(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/screenshot/start", r.handleScreenshotStart)
	mux.HandleFunc("POST /api/screenshot/stop", r.handleScreenshotStop)
	mux.HandleFunc("POST /api/screenshot/pause", r.handleScreenshotPause)
	mux.HandleFunc("POST /api/screenshot/resume", r.handleScreenshotResume)
	mux.HandleFunc("PUT /api/screenshot/fps", r.handleScreenshotSetFPS)
	mux.HandleFunc("PUT /api/screenshot/output", r.handleScreenshotSetOutput)
	mux.HandleFunc("GET /api/screenshot/status", r.handleScreenshotStatus)
	mux.HandleFunc("GET /api/screenshot/raw", r.handleScreenshotRaw)
}

type screenshotSetFPSRequest struct {
	FPS int32 `json:"fps"`
}

type screenshotSetFPSResponse struct {
	FPS int32 `json:"fps"`
}

type screenshotSetOutputRequest struct {
	Output maaservice.ScreenshotOutput `json:"output"`
}

type screenshotOutputStatusResponse struct {
	Output maaservice.ScreenshotOutput `json:"output"`
	JPEG   bool                        `json:"jpeg"`
	H264   bool                        `json:"h264"`
	H265   bool                        `json:"h265"`
}

type screenshotStatusResponse struct {
	Running        bool                              `json:"running"`
	Paused         bool                              `json:"paused"`
	OutputActive   bool                              `json:"output_active"`
	FPS            int32                             `json:"fps"`
	Output         maaservice.ScreenshotOutput       `json:"output"`
	JPEG           bool                              `json:"jpeg"`
	H264           bool                              `json:"h264"`
	H265           bool                              `json:"h265"`
	OverlayState   maaservice.ScreenshotOverlayState `json:"overlay_state"`
	OverlayMessage string                            `json:"overlay_message"`
}

// --- Screenshot handlers ---

func (r *router) handleScreenshotStart(w http.ResponseWriter, _ *http.Request) {
	r.deps.ScreenshotService.Start()
	response.OK(w, nil)
}

func (r *router) handleScreenshotStop(w http.ResponseWriter, _ *http.Request) {
	r.deps.ScreenshotService.Stop()
	response.OK(w, nil)
}

func (r *router) handleScreenshotPause(w http.ResponseWriter, _ *http.Request) {
	r.deps.ScreenshotService.Pause()
	response.OK(w, nil)
}

func (r *router) handleScreenshotResume(w http.ResponseWriter, _ *http.Request) {
	r.deps.ScreenshotService.Resume()
	response.OK(w, nil)
}

func (r *router) handleScreenshotSetFPS(w http.ResponseWriter, req *http.Request) {
	var payload screenshotSetFPSRequest
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		response.Fail(w, http.StatusBadRequest, "invalid json body")
		return
	}
	r.deps.ScreenshotService.SetFPS(payload.FPS)
	response.OK(w, screenshotSetFPSResponse{FPS: r.deps.ScreenshotService.GetFPS()})
}

func (r *router) handleScreenshotSetOutput(w http.ResponseWriter, req *http.Request) {
	var payload screenshotSetOutputRequest
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		response.Fail(w, http.StatusBadRequest, "invalid json body")
		return
	}

	outputs := r.deps.ScreenshotService.SetOutputDemand(payload.Output)
	response.OK(w, screenshotOutputStatusResponse{
		Output: outputs,
		JPEG:   r.deps.ScreenshotService.OutputEnabled(maaservice.ScreenshotOutputJPEG),
		H264:   r.deps.ScreenshotService.OutputEnabled(maaservice.ScreenshotOutputH264),
		H265:   r.deps.ScreenshotService.OutputEnabled(maaservice.ScreenshotOutputH265),
	})
}

func (r *router) handleScreenshotStatus(w http.ResponseWriter, _ *http.Request) {
	response.OK(w, screenshotStatusResponse{
		Running:        r.deps.ScreenshotService.Running(),
		Paused:         r.deps.ScreenshotService.Paused(),
		OutputActive:   r.deps.ScreenshotService.OutputActive(),
		FPS:            r.deps.ScreenshotService.GetFPS(),
		Output:         r.deps.ScreenshotService.OutputDemand(),
		JPEG:           r.deps.ScreenshotService.OutputEnabled(maaservice.ScreenshotOutputJPEG),
		H264:           r.deps.ScreenshotService.OutputEnabled(maaservice.ScreenshotOutputH264),
		H265:           r.deps.ScreenshotService.OutputEnabled(maaservice.ScreenshotOutputH265),
		OverlayState:   r.deps.ScreenshotService.OverlayState(),
		OverlayMessage: r.deps.ScreenshotService.OverlayMessage(),
	})
}

func (r *router) handleScreenshotRaw(w http.ResponseWriter, req *http.Request) {
	img := r.deps.ScreenshotService.RawFrame()
	if img == nil {
		response.Fail(w, http.StatusNotFound, "no raw frame available")
		return
	}
	if err := maaservice.WriteImageResponse(w, req, img); err != nil {
		response.Fail(w, http.StatusBadRequest, err.Error())
		return
	}
}
