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
	Entry            string          `json:"entry"`
	PipelineOverride json.RawMessage `json:"pipeline_override"`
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

func (r *router) handleTaskStop(w http.ResponseWriter, _ *http.Request) {
	taskLog.Info().Msg("stop request")
	r.deps.StatusStore.SetTask("stopped")
	r.deps.Hub.BroadcastJSON(ws.Message{Type: "status.update", Payload: r.deps.StatusStore.Get()})
	r.deps.TaskerService.StopTask()
	response.OK(w, nil)
}

func (r *router) handleTaskNodes(w http.ResponseWriter, _ *http.Request) {
	nodes := r.deps.TaskerService.GetNodeList()
	response.OK(w, nodes)
}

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
