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
	FPS int32 `json:"fps" example:"15"` // Target frames per second; clamped to the 1-30 range.
}

type screenshotSetFPSResponse struct {
	FPS int32 `json:"fps" example:"15"` // Effective FPS after clamping.
}

type screenshotSetOutputRequest struct {
	Output maaservice.ScreenshotOutput `json:"output" example:"1"` // Output bitmask: JPEG=1, H264=2, H265=4.
}

type screenshotOutputStatusResponse struct {
	Output maaservice.ScreenshotOutput `json:"output"` // Requested output bitmask.
	JPEG   bool                        `json:"jpeg"`   // Whether JPEG output is enabled.
	H264   bool                        `json:"h264"`   // Whether H264 output is enabled.
	H265   bool                        `json:"h265"`   // Whether H265 output is enabled.
}

type screenshotStatusResponse struct {
	Running        bool                              `json:"running"`         // Whether the screenshot loop is running.
	Paused         bool                              `json:"paused"`          // Whether the screenshot loop is paused.
	OutputActive   bool                              `json:"output_active"`   // Whether output encoding is currently active.
	FPS            int32                             `json:"fps"`             // Effective frames per second.
	Output         maaservice.ScreenshotOutput       `json:"output"`          // Requested output bitmask.
	JPEG           bool                              `json:"jpeg"`            // Whether JPEG output is enabled.
	H264           bool                              `json:"h264"`            // Whether H264 output is enabled.
	H265           bool                              `json:"h265"`            // Whether H265 output is enabled.
	OverlayState   maaservice.ScreenshotOverlayState `json:"overlay_state"`   // Overlay state: none, disconnected, paused, or failed.
	OverlayMessage string                            `json:"overlay_message"` // Human-readable overlay message.
}

// --- Screenshot handlers ---

// handleScreenshotStart starts the screenshot loop.
//
// @Summary Start screenshots
// @Description Starts periodic screenshot capture and WebSocket delivery.
// @ID startScreenshots
// @Tags screenshot
// @Produce json
// @Success 200 {object} response.Envelope "data is always null"
// @Router /api/screenshot/start [post]
func (r *router) handleScreenshotStart(w http.ResponseWriter, _ *http.Request) {
	r.deps.ScreenshotService.Start()
	response.OK(w, nil)
}

// handleScreenshotStop stops the screenshot loop.
//
// @Summary Stop screenshots
// @Description Stops screenshot capture and clears the running state.
// @ID stopScreenshots
// @Tags screenshot
// @Produce json
// @Success 200 {object} response.Envelope "data is always null"
// @Router /api/screenshot/stop [post]
func (r *router) handleScreenshotStop(w http.ResponseWriter, _ *http.Request) {
	r.deps.ScreenshotService.Stop()
	response.OK(w, nil)
}

// handleScreenshotPause pauses the screenshot loop.
//
// @Summary Pause screenshots
// @Description Pauses screenshot capture without stopping the loop.
// @ID pauseScreenshots
// @Tags screenshot
// @Produce json
// @Success 200 {object} response.Envelope "data is always null"
// @Router /api/screenshot/pause [post]
func (r *router) handleScreenshotPause(w http.ResponseWriter, _ *http.Request) {
	r.deps.ScreenshotService.Pause()
	response.OK(w, nil)
}

// handleScreenshotResume resumes the screenshot loop.
//
// @Summary Resume screenshots
// @Description Resumes screenshot capture after a pause.
// @ID resumeScreenshots
// @Tags screenshot
// @Produce json
// @Success 200 {object} response.Envelope "data is always null"
// @Router /api/screenshot/resume [post]
func (r *router) handleScreenshotResume(w http.ResponseWriter, _ *http.Request) {
	r.deps.ScreenshotService.Resume()
	response.OK(w, nil)
}

// handleScreenshotSetFPS updates the screenshot frame rate.
//
// @Summary Set screenshot FPS
// @Description Sets the target frame rate, clamped to 1-30 FPS, and returns the effective value.
// @ID setScreenshotFPS
// @Tags screenshot
// @Accept json
// @Produce json
// @Param body body screenshotSetFPSRequest true "Target FPS"
// @Success 200 {object} response.EnvelopeG[screenshotSetFPSResponse]
// @Failure 400 {object} response.Envelope
// @Router /api/screenshot/fps [put]
func (r *router) handleScreenshotSetFPS(w http.ResponseWriter, req *http.Request) {
	var payload screenshotSetFPSRequest
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		response.Fail(w, http.StatusBadRequest, "invalid json body")
		return
	}
	r.deps.ScreenshotService.SetFPS(payload.FPS)
	response.OK(w, screenshotSetFPSResponse{FPS: r.deps.ScreenshotService.GetFPS()})
}

// handleScreenshotSetOutput updates the requested screenshot output formats.
//
// @Summary Set screenshot output formats
// @Description Replaces the output demand bitmask and returns the resulting format flags.
// @ID setScreenshotOutput
// @Tags screenshot
// @Accept json
// @Produce json
// @Param body body screenshotSetOutputRequest true "Output bitmask"
// @Success 200 {object} response.EnvelopeG[screenshotOutputStatusResponse]
// @Failure 400 {object} response.Envelope
// @Router /api/screenshot/output [put]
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

// handleScreenshotStatus returns the screenshot pipeline status.
//
// @Summary Get screenshot status
// @Description Returns running/paused state, FPS, requested output formats, and overlay information.
// @ID getScreenshotStatus
// @Tags screenshot
// @Produce json
// @Success 200 {object} response.EnvelopeG[screenshotStatusResponse]
// @Router /api/screenshot/status [get]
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

// handleScreenshotRaw serves the latest raw screenshot frame.
//
// @Summary Get raw screenshot frame
// @Description Returns the latest raw frame as binary content. The default format is PNG; use format=jpeg for JPEG. A 404 JSON envelope is returned when no frame is available. Success responses are binary image/png or image/jpeg; error responses are JSON envelopes.
// @ID getRawScreenshot
// @Tags screenshot
// @Produce png,jpeg
// @Param format query string false "Image format; PNG by default" Enums(jpeg,png)
// @Success 200 "Image bytes (image/png or image/jpeg)"
// @Success 304 "Not modified (If-None-Match matched the current ETag)"
// @Failure 400 "Invalid format or image could not be encoded (JSON envelope)"
// @Failure 404 "No raw frame available (JSON envelope)"
// @Router /api/screenshot/raw [get]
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
