package httpapi

import (
	"net/http"

	"github.com/gorilla/websocket"

	"github.com/MaaXYZ/MaaDebugger/frontend"
	"github.com/MaaXYZ/MaaDebugger/internal/configstore"
	"github.com/MaaXYZ/MaaDebugger/internal/logger"
	"github.com/MaaXYZ/MaaDebugger/internal/maaservice"
	"github.com/MaaXYZ/MaaDebugger/internal/state"
	"github.com/MaaXYZ/MaaDebugger/internal/ws"
)

var (
	httpLog       = logger.For(logger.ComponentHTTP)
	controllerLog = logger.For(logger.ComponentController)
	agentLog      = logger.For(logger.ComponentAgent)
	resourceLog   = logger.For(logger.ComponentResource)
	taskLog       = logger.For(logger.ComponentTask)
	interfaceLog  = logger.For(logger.ComponentInterface)
)

type Dependencies struct {
	StatusStore       *state.Store
	Hub               *ws.Hub
	ControllerService *maaservice.ControllerService
	ResourceService   *maaservice.ResourceService
	TaskerService     *maaservice.TaskerService
	AgentService      *maaservice.AgentService
	ScreenshotService *maaservice.ScreenshotService
	ConfigStore       *configstore.Store
	Channel           string
}

type router struct {
	deps     Dependencies
	upgrader websocket.Upgrader
}

func NewRouter(deps Dependencies) http.Handler {
	r := &router{
		deps: deps,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(_ *http.Request) bool { return true },
		},
	}

	// 设置事件回调：将 Tasker 事件通过 WS 广播（不在 sink 中渲染）
	deps.TaskerService.SetEventCallback(func(msg map[string]any) {
		deps.Hub.BroadcastJSON(ws.Message{Type: "task.event", Payload: msg})
	})

	mux := http.NewServeMux()

	// API routes
	r.registerInternal(mux)
	r.registerSystem(mux)
	r.registerConfig(mux)
	r.registerController(mux)
	r.registerPath(mux)
	r.registerInterface(mux)
	r.registerResource(mux)
	r.registerPipeline(mux)
	r.registerTask(mux)
	r.registerAgent(mux)
	r.registerScreenshot(mux)
	r.registerClear(mux)
	r.registerUpdate(mux)
	r.registerWS(mux)
	r.registerOpenAPI(mux)

	// Serve embedded frontend SPA for all non-API routes
	frontendHandler := frontend.Handler()
	mux.Handle("/", frontendHandler)

	return recoverer(logging(cors(mux)))
}
