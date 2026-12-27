package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/MaaXYZ/MaaDebugger/internal/maaservice"
	"github.com/MaaXYZ/MaaDebugger/internal/response"
	"github.com/MaaXYZ/MaaDebugger/internal/ws"
)

func (r *router) registerTask(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/task/run", r.handleTaskRun)
	mux.HandleFunc("POST /api/task/stop", r.handleTaskStop)
	mux.HandleFunc("GET /api/task/nodes", r.handleTaskNodes)
	mux.HandleFunc("GET /api/task/node/{name}", r.handleTaskNodeDetail)
	mux.HandleFunc("GET /api/task/node-data/{name}", r.handleTaskNodeData)
	mux.HandleFunc("GET /api/task/reco/{id}", r.handleTaskRecoDetail)
	mux.HandleFunc("GET /api/task/action/{id}", r.handleTaskActionDetail)
	mux.HandleFunc("GET /api/task/image/{id}", r.handleTaskImage)
}

type taskRunRequest struct {
	Entry            string          `json:"entry" example:"MyTask"`                 // Task entry name to run.
	PipelineOverride json.RawMessage `json:"pipeline_override" swaggertype:"object"` // Optional inline pipeline override as a JSON object.
}

type taskCompletedPayload struct {
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
	Entry   string `json:"entry,omitempty"`
	Stopped bool   `json:"stopped,omitempty"`
}

func parseOptionalInt64Query(req *http.Request, key string) (int64, error) {
	value := strings.TrimSpace(req.URL.Query().Get(key))
	if value == "" {
		return 0, nil
	}
	return strconv.ParseInt(value, 10, 64)
}

// handleTaskRun starts a task asynchronously.
//
// @Summary Run task
// @Description Starts the named task entry and returns immediately. The task runs in the background; listen for the task.completed WebSocket message for the final result and watch status.update for state changes. Returns 409 when a task is already running and 400 for invalid input.
// @ID runTask
// @Tags task
// @Accept json
// @Produce json
// @Param body body taskRunRequest true "Task entry and optional pipeline override"
// @Success 200 {object} response.Envelope "task accepted; data is always null"
// @Failure 400 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Router /api/task/run [post]
func (r *router) handleTaskRun(w http.ResponseWriter, req *http.Request) {
	// 防止重复提交：如果已经在 running 状态则拒绝
	if r.deps.StatusStore.GetTask() == "running" {
		response.Fail(w, http.StatusConflict, "A task is already running")
		return
	}

	var payload taskRunRequest
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		taskLog.Warn().Err(err).Msg("run request: invalid json body")
		response.Fail(w, http.StatusBadRequest, "Invalid json body")
		return
	}
	if payload.Entry == "" {
		response.Fail(w, http.StatusBadRequest, "Entry is required")
		return
	}

	taskLog.Info().Str("entry", payload.Entry).Msg("run request")
	r.deps.ScreenshotService.OnTaskStarted()
	r.deps.StatusStore.SetTask("running")
	r.deps.Hub.BroadcastJSON(ws.Message{Type: "status.update", Payload: r.deps.StatusStore.Get()})

	// 异步执行任务，立即返回
	go func() {
		defer func() {
			if rv := recover(); rv != nil {
				taskLog.Error().
					Interface("panic", rv).
					Str("stack", string(debug.Stack())).
					Msg("run panic in goroutine")
				r.deps.ScreenshotService.OnTaskEnded()
				r.deps.StatusStore.SetTask("failed")
				r.deps.Hub.BroadcastJSON(ws.Message{Type: "status.update", Payload: r.deps.StatusStore.Get()})
				r.deps.Hub.BroadcastJSON(ws.Message{
					Type:    "task.completed",
					Payload: taskCompletedPayload{Success: false, Error: fmt.Sprintf("internal panic: %v", rv)},
				})
			}
		}()

		result := r.deps.TaskerService.RunTask(payload.Entry, payload.PipelineOverride)

		if result.Success {
			r.deps.ScreenshotService.OnTaskEnded()
			r.deps.StatusStore.SetTask("success")
			taskLog.Info().Str("entry", payload.Entry).Str("status", "success").Msg("run succeeded")
			r.deps.Hub.BroadcastJSON(ws.Message{Type: "status.update", Payload: r.deps.StatusStore.Get()})
			r.deps.Hub.BroadcastJSON(ws.Message{
				Type:    "task.completed",
				Payload: taskCompletedPayload{Success: true, Entry: payload.Entry},
			})
			return
		}

		// 用户主动停止任务后 RunTask 也会返回失败，此时状态已被 handleTaskStop 设为 stopped，
		// 不应覆盖为 failed。
		if r.deps.StatusStore.GetTask() == "stopped" {
			r.deps.ScreenshotService.OnTaskEnded()
			taskLog.Info().Str("entry", payload.Entry).Str("status", "stopped").Msg("run ended after user stop")
			r.deps.Hub.BroadcastJSON(ws.Message{
				Type:    "task.completed",
				Payload: taskCompletedPayload{Success: false, Stopped: true, Entry: payload.Entry},
			})
			return
		}

		r.deps.ScreenshotService.OnTaskEnded()
		r.deps.StatusStore.SetTask("failed")
		taskLog.Warn().Str("entry", payload.Entry).Str("status", "failed").Str("error", result.Error).Msg("run failed")
		r.deps.Hub.BroadcastJSON(ws.Message{Type: "status.update", Payload: r.deps.StatusStore.Get()})
		r.deps.Hub.BroadcastJSON(ws.Message{
			Type:    "task.completed",
			Payload: taskCompletedPayload{Success: false, Error: result.Error, Entry: payload.Entry},
		})
	}()

	// 立即返回，告知前端任务已提交
	response.OK(w, nil)
}

// handleTaskStop requests the running task to stop.
//
// @Summary Stop task
// @Description Sets the task status to stopped and asks the tasker to stop. The task.completed WebSocket message reports whether it was stopped.
// @ID stopTask
// @Tags task
// @Produce json
// @Success 200 {object} response.Envelope "data is always null"
// @Router /api/task/stop [post]
func (r *router) handleTaskStop(w http.ResponseWriter, _ *http.Request) {
	taskLog.Info().Msg("stop request")
	r.deps.StatusStore.SetTask("stopped")
	r.deps.Hub.BroadcastJSON(ws.Message{Type: "status.update", Payload: r.deps.StatusStore.Get()})
	r.deps.TaskerService.StopTask()
	response.OK(w, nil)
}

// handleTaskNodes lists task nodes from the loaded resource.
//
// @Summary List task nodes
// @Description Returns the sorted list of task node names from the currently loaded resource. Returns an empty list when no resource is loaded.
// @ID listTaskNodes
// @Tags task
// @Produce json
// @Success 200 {object} response.EnvelopeG[[]string]
// @Router /api/task/nodes [get]
func (r *router) handleTaskNodes(w http.ResponseWriter, _ *http.Request) {
	nodes := r.deps.TaskerService.GetNodeList()
	response.OK(w, nodes)
}

// handleTaskNodeDetail returns the latest runtime detail for a task node.
//
// @Summary Get task node detail
// @Description Returns the latest recognition and action details for the named task node.
// @ID getTaskNodeDetail
// @Tags task
// @Produce json
// @Param name path string true "Task node name"
// @Success 200 {object} response.EnvelopeG[maaservice.NodeDetailResponse]
// @Failure 400 {object} response.Envelope
// @Router /api/task/node/{name} [get]
func (r *router) handleTaskNodeDetail(w http.ResponseWriter, req *http.Request) {
	name := req.PathValue("name")
	if name == "" {
		response.Fail(w, http.StatusBadRequest, "name is required")
		return
	}

	detail, err := r.deps.TaskerService.GetLatestNodeDetail(name)
	if err != nil {
		response.Fail(w, http.StatusBadRequest, err.Error())
		return
	}

	response.OK(w, detail)
}

// handleTaskNodeData returns the raw definition of a task node.
//
// @Summary Get task node data
// @Description Returns the node's original JSON definition. Optional reco_id/action_id select a specific runtime occurrence; when omitted, the latest mapping is used.
// @ID getTaskNodeData
// @Tags task
// @Produce json
// @Param name path string true "Task node name"
// @Param reco_id query integer false "Recognition result id to look up"
// @Param action_id query integer false "Action result id to look up"
// @Success 200 {object} response.EnvelopeG[maaservice.NodeDataResponse]
// @Failure 400 {object} response.Envelope
// @Router /api/task/node-data/{name} [get]
func (r *router) handleTaskNodeData(w http.ResponseWriter, req *http.Request) {
	name := req.PathValue("name")
	if name == "" {
		response.Fail(w, http.StatusBadRequest, "name is required")
		return
	}

	recoID, err := parseOptionalInt64Query(req, "reco_id")
	if err != nil {
		response.Fail(w, http.StatusBadRequest, "invalid reco id")
		return
	}
	actionID, err := parseOptionalInt64Query(req, "action_id")
	if err != nil {
		response.Fail(w, http.StatusBadRequest, "invalid action id")
		return
	}

	detail, err := r.deps.TaskerService.GetNode(name, recoID, actionID)
	if err != nil {
		response.Fail(w, http.StatusBadRequest, err.Error())
		return
	}

	response.OK(w, detail)
}

// handleTaskRecoDetail returns a recognition result by id.
//
// @Summary Get recognition detail
// @Description Returns the recognition result, including result boxes and associated images, for the given recognition id.
// @ID getTaskRecognitionDetail
// @Tags task
// @Produce json
// @Param id path integer true "Recognition result id"
// @Success 200 {object} response.EnvelopeG[maaservice.RecoDetailResponse]
// @Failure 400 {object} response.Envelope
// @Router /api/task/reco/{id} [get]
func (r *router) handleTaskRecoDetail(w http.ResponseWriter, req *http.Request) {
	idStr := req.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Fail(w, http.StatusBadRequest, "invalid reco id")
		return
	}
	detail, err := r.deps.TaskerService.GetRecognitionDetailByID(id)
	if err != nil {
		response.Fail(w, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(w, detail)
}

// handleTaskActionDetail returns an action result by id.
//
// @Summary Get action detail
// @Description Returns the action result, including its box and optional images, for the given action id.
// @ID getTaskActionDetail
// @Tags task
// @Produce json
// @Param id path integer true "Action result id"
// @Success 200 {object} response.EnvelopeG[maaservice.ActionDetailResp]
// @Failure 400 {object} response.Envelope
// @Router /api/task/action/{id} [get]
func (r *router) handleTaskActionDetail(w http.ResponseWriter, req *http.Request) {
	idStr := req.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Fail(w, http.StatusBadRequest, "invalid action id")
		return
	}
	detail, err := r.deps.TaskerService.GetActionDetailByID(id)
	if err != nil {
		response.Fail(w, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(w, detail)
}

// handleTaskImage serves a cached task image.
//
// @Summary Get task image
// @Description Returns a cached recognition or action image as binary content. The default format is JPEG; use format=png for PNG. Image ids come from ImageRef.id in node, recognition, and action details. Success responses are binary image/png or image/jpeg; error responses are JSON envelopes.
// @ID getTaskImage
// @Tags task
// @Produce png,jpeg
// @Param id path string true "Image id from ImageRef.id"
// @Param format query string false "Image format; JPEG by default" Enums(jpeg,png)
// @Success 200 "Image bytes (image/jpeg or image/png)"
// @Success 304 "Not modified (If-None-Match matched the current ETag)"
// @Failure 400 "Invalid format or image could not be encoded (JSON envelope)"
// @Failure 404 "Image not found (JSON envelope)"
// @Router /api/task/image/{id} [get]
func (r *router) handleTaskImage(w http.ResponseWriter, req *http.Request) {
	id := strings.TrimSpace(req.PathValue("id"))
	if id == "" {
		response.Fail(w, http.StatusBadRequest, "image id is required")
		return
	}
	item, ok := r.deps.TaskerService.GetTaskImage(id)
	if !ok {
		response.Fail(w, http.StatusNotFound, "image not found")
		return
	}
	if err := maaservice.WriteTaskImageResponse(w, req, item); err != nil {
		response.Fail(w, http.StatusBadRequest, err.Error())
		return
	}
}
