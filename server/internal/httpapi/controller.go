package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"unicode"

	maa "github.com/MaaXYZ/maa-framework-go/v4"

	"github.com/MaaXYZ/MaaDebugger/internal/maaservice"
	"github.com/MaaXYZ/MaaDebugger/internal/response"
	"github.com/MaaXYZ/MaaDebugger/internal/ws"
)

func (r *router) registerController(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/controller/detect/adb", r.handleDetectAdb)
	mux.HandleFunc("GET /api/controller/detect/desktop", r.handleDetectDesktop)
	mux.HandleFunc("POST /api/controller/connect", r.handleControllerConnect)
	mux.HandleFunc("POST /api/controller/disconnect", r.handleControllerDisconnect)
	mux.HandleFunc("GET /api/controller/methods", r.handleGetControllerMethods)
}

type controllerConnectRequest struct {
	displayOptions
	Type                 string `json:"type" enums:"adb,win32,gamepad,playcover,wlroot" example:"adb"` // Controller type.
	AdbPath              string `json:"adb_path" example:"adb"`                                        // Path to the adb executable (adb only).
	AdbAddress           string `json:"adb_address" example:"127.0.0.1:5555"`                          // ADB device address (adb only).
	AdbScreencapMethod   string `json:"adb_screencap_method"`                                          // ADB screencap method; empty uses the framework default.
	AdbInputMethod       string `json:"adb_input_method"`                                              // ADB input method; empty uses the framework default.
	AdbConfig            string `json:"adb_config"`                                                    // Extra ADB configuration (adb only).
	Hwnd                 string `json:"hwnd" example:"0x12345"`                                        // Window handle in decimal or 0x-prefixed hex (win32/gamepad).
	Win32ScreencapMethod string `json:"win32_screencap_method"`                                        // Win32 screencap method; empty uses the framework default.
	Win32MouseMethod     string `json:"win32_mouse_method"`                                            // Win32 mouse method; empty uses the framework default.
	Win32KeyboardMethod  string `json:"win32_keyboard_method"`                                         // Win32 keyboard method; empty uses the framework default.
	GamepadScreencap     string `json:"gamepad_screencap_method"`                                      // Gamepad screencap method; empty uses the framework default.
	GamepadType          string `json:"gamepad_type"`                                                  // Gamepad type; empty uses Xbox 360.
	PlayCoverAddress     string `json:"playcover_address" example:"127.0.0.1:1717"`                    // PlayCover address (playcover only; required).
	PlayCoverUUID        string `json:"playcover_uuid"`                                                // PlayCover application UUID (playcover only).
	WlrootSocketPath     string `json:"wlroot_socket_path" example:"/run/user/1000/wayland-0"`         // Wayland socket path (wlroot only; required).
}

type controllerConnectResponse struct {
	Type string `json:"type"`
}

type adbDeviceInfo struct {
	Name             string `json:"name"`
	AdbPath          string `json:"adb_path"`
	Address          string `json:"address"`
	ScreencapMethods string `json:"screencap_methods"`
	InputMethods     string `json:"input_methods"`
	Config           string `json:"config"`
}

// handleDetectAdb discovers available ADB devices.
//
// @Summary Detect ADB devices
// @Description Queries MaaFramework for available ADB devices. Returns 400 if detection fails, for example when adb is unavailable.
// @ID detectAdbDevices
// @Tags controller
// @Produce json
// @Success 200 {object} response.EnvelopeG[[]adbDeviceInfo]
// @Failure 400 {object} response.Envelope
// @Router /api/controller/detect/adb [get]
func (r *router) handleDetectAdb(w http.ResponseWriter, _ *http.Request) {
	controllerLog.Info().Msg("detect adb devices request")
	devices, err := maa.FindAdbDevices()
	if err != nil {
		controllerLog.Error().Err(err).Msg("find adb devices failed")
		response.Fail(w, http.StatusBadRequest, fmt.Sprintf("find adb devices failed: %v", err))
		return
	}

	result := make([]adbDeviceInfo, 0, len(devices))
	for _, d := range devices {
		if d == nil {
			continue
		}
		result = append(result, adbDeviceInfo{
			Name:             d.Name,
			AdbPath:          d.AdbPath,
			Address:          d.Address,
			ScreencapMethods: fmt.Sprintf("%v", d.ScreencapMethod),
			InputMethods:     fmt.Sprintf("%v", d.InputMethod),
			Config:           d.Config,
		})
	}

	controllerLog.Info().Int("count", len(result)).Msg("detect adb devices result")
	response.OK(w, result)
}

type desktopWindowInfo struct {
	Hwnd       string `json:"hwnd"`
	WindowName string `json:"window_name"`
	ClassName  string `json:"class_name"`
}

// handleDetectDesktop discovers desktop windows.
//
// @Summary Detect desktop windows
// @Description Lists desktop windows and optionally filters them by class name or window title. Filters accept substrings or regular expressions and can be combined with and/or and parentheses.
// @ID detectDesktopWindows
// @Tags controller
// @Produce json
// @Param class_regex query string false "Filter by window class name"
// @Param window_regex query string false "Filter by window title"
// @Success 200 {object} response.EnvelopeG[[]desktopWindowInfo]
// @Failure 400 {object} response.Envelope
// @Router /api/controller/detect/desktop [get]
func (r *router) handleDetectDesktop(w http.ResponseWriter, req *http.Request) {
	classRegex := req.URL.Query().Get("class_regex")
	windowRegex := req.URL.Query().Get("window_regex")
	controllerLog.Info().Str("class_regex", classRegex).Str("window_regex", windowRegex).Msg("detect desktop windows request")

	windows, err := maa.FindDesktopWindows()
	if err != nil {
		controllerLog.Error().Err(err).Msg("find desktop windows failed")
		response.Fail(w, http.StatusBadRequest, fmt.Sprintf("find desktop windows failed: %v", err))
		return
	}

	result := make([]desktopWindowInfo, 0, len(windows))
	for _, win := range windows {
		if win == nil {
			continue
		}
		result = append(result, desktopWindowInfo{
			Hwnd:       fmt.Sprintf("%v", win.Handle),
			WindowName: win.WindowName,
			ClassName:  win.ClassName,
		})
	}

	if classRegex != "" {
		filtered := make([]desktopWindowInfo, 0, len(result))
		for _, w := range result {
			if containsOrRegexMatch(w.ClassName, classRegex) {
				filtered = append(filtered, w)
			}
		}
		result = filtered
	}
	if windowRegex != "" {
		filtered := make([]desktopWindowInfo, 0, len(result))
		for _, w := range result {
			if containsOrRegexMatch(w.WindowName, windowRegex) {
				filtered = append(filtered, w)
			}
		}
		result = filtered
	}

	controllerLog.Info().Int("total", len(windows)).Int("filtered", len(result)).Msg("detect desktop windows result")
	response.OK(w, result)
}

// handleControllerConnect connects a controller.
//
// @Summary Connect controller
// @Description Connects a controller of the given type. Required fields by type: adb uses adb_path/adb_address/adb_screencap_method/adb_input_method/adb_config; win32 requires hwnd and accepts win32_* fields; gamepad requires hwnd and accepts gamepad_* fields; playcover requires playcover_address and accepts playcover_uuid; wlroot requires wlroot_socket_path.
// @Description display_short_side, display_long_side, display_expand, and display_raw are mutually exclusive. On success the controller status becomes connected and status.update is broadcast over WebSocket.
// @ID connectController
// @Tags controller
// @Accept json
// @Produce json
// @Param body body controllerConnectRequest true "Controller connection parameters"
// @Success 200 {object} response.EnvelopeG[controllerConnectResponse]
// @Failure 400 {object} response.Envelope
// @Router /api/controller/connect [post]
func (r *router) handleControllerConnect(w http.ResponseWriter, req *http.Request) {
	var payload controllerConnectRequest
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		controllerLog.Warn().Err(err).Msg("connect request: invalid json body")
		response.Fail(w, http.StatusBadRequest, "invalid json body")
		return
	}

	ctrlType := strings.TrimSpace(payload.Type)
	if ctrlType == "" {
		controllerLog.Warn().Msg("connect request: missing controller type")
		response.Fail(w, http.StatusBadRequest, "missing controller type")
		return
	}

	option, err := payload.screenshotOption()
	if err != nil {
		response.Fail(w, http.StatusBadRequest, err.Error())
		return
	}

	// 设置 connecting 状态并广播
	r.deps.StatusStore.SetController("connecting")
	r.deps.Hub.BroadcastJSON(ws.Message{Type: "status.update", Payload: r.deps.StatusStore.Get()})
	controllerLog.Info().Str("type", ctrlType).Str("status", "connecting").Msg("controller status updated")

	// A failed reconnect leaves the previous controller in place.
	failConnect := func(message string) {
		status := "disconnected"
		if r.deps.ControllerService.Connected() {
			status = "connected"
		}
		r.deps.StatusStore.SetController(status)
		r.deps.Hub.BroadcastJSON(ws.Message{Type: "status.update", Payload: r.deps.StatusStore.Get()})
		controllerLog.Warn().Str("type", ctrlType).Str("status", status).Str("error", message).Msg("connect failed")
		response.Fail(w, http.StatusBadRequest, message)
	}

	var result maaservice.ConnectControllerResult

	switch ctrlType {
	case "adb":
		adbPath := strings.TrimSpace(payload.AdbPath)
		adbAddress := strings.TrimSpace(payload.AdbAddress)
		screencapMethod := orDefault(strings.TrimSpace(payload.AdbScreencapMethod), maaservice.ADBScreencapDefault)
		inputMethod := orDefault(strings.TrimSpace(payload.AdbInputMethod), maaservice.ADBInputDefault)
		adbConfig := strings.TrimSpace(payload.AdbConfig)

		controllerLog.Info().
			Str("type", ctrlType).
			Str("adb_path", adbPath).
			Str("adb_address", adbAddress).
			Str("screencap_method", screencapMethod).
			Str("input_method", inputMethod).
			Str("adb_config", adbConfig).
			Msg("connecting controller")

		result = r.deps.ControllerService.ConnectAdb(
			adbPath, adbAddress, screencapMethod, inputMethod, adbConfig, option,
		)

	case "win32":
		hwnd := strings.TrimSpace(payload.Hwnd)
		if hwnd == "" {
			controllerLog.Warn().Str("type", ctrlType).Msg("connect request: hwnd is empty")
			failConnect("hwnd is required for Win32 controller")
			return
		}
		screencapMethod := orDefault(strings.TrimSpace(payload.Win32ScreencapMethod), maaservice.WindowScreencapGDI)
		mouseMethod := orDefault(strings.TrimSpace(payload.Win32MouseMethod), maaservice.Win32InputSeize)
		keyboardMethod := orDefault(strings.TrimSpace(payload.Win32KeyboardMethod), maaservice.Win32InputSeize)

		controllerLog.Info().
			Str("type", ctrlType).
			Str("hwnd", hwnd).
			Str("screencap_method", screencapMethod).
			Str("mouse_method", mouseMethod).
			Str("keyboard_method", keyboardMethod).
			Msg("connecting controller")

		result = r.deps.ControllerService.ConnectWin32(
			hwnd, screencapMethod, mouseMethod, keyboardMethod, option,
		)

	case "gamepad":
		hwnd := strings.TrimSpace(payload.Hwnd)
		if hwnd == "" {
			controllerLog.Warn().Str("type", ctrlType).Msg("connect request: hwnd is empty")
			failConnect("hwnd is required for Gamepad controller")
			return
		}
		screencapMethod := orDefault(strings.TrimSpace(payload.GamepadScreencap), maaservice.WindowScreencapGDI)
		gamepadType := orDefault(strings.TrimSpace(payload.GamepadType), maaservice.GamepadTypeXbox360)

		controllerLog.Info().
			Str("type", ctrlType).
			Str("hwnd", hwnd).
			Str("screencap_method", screencapMethod).
			Str("gamepad_type", gamepadType).
			Msg("connecting controller")

		result = r.deps.ControllerService.ConnectGamepad(
			hwnd, screencapMethod, gamepadType, option,
		)

	case "playcover":
		address := strings.TrimSpace(payload.PlayCoverAddress)
		uuid := strings.TrimSpace(payload.PlayCoverUUID)
		if address == "" {
			controllerLog.Warn().Str("type", ctrlType).Msg("connect request: address is empty")
			failConnect("address is required for PlayCover controller")
			return
		}

		controllerLog.Info().
			Str("type", ctrlType).
			Str("address", address).
			Str("uuid", uuid).
			Msg("connecting controller")

		result = r.deps.ControllerService.ConnectPlayCover(address, uuid, option)

	case "wlroot":
		wlrSocketPath := strings.TrimSpace(payload.WlrootSocketPath)
		if wlrSocketPath == "" {
			controllerLog.Warn().Str("type", ctrlType).Msg("connect request: socket path is empty")
			failConnect("socket path is required for WlRoot controller")
			return
		}

		controllerLog.Info().
			Str("type", ctrlType).
			Str("socket_path", wlrSocketPath).
			Msg("connecting controller")

		result = r.deps.ControllerService.ConnectWlRoot(wlrSocketPath, option)

	case "custom":
		// TODO

	default:
		controllerLog.Warn().Str("type", ctrlType).Msg("unsupported controller type")
		failConnect(fmt.Sprintf("unsupported controller type: %s", ctrlType))
		return

	}

	// 记录连接结果
	if !result.Success {
		failConnect(result.Error)
		return
	}
	r.deps.StatusStore.SetController("connected")
	controllerLog.Info().Str("type", ctrlType).Str("status", "connected").Msg("connect succeeded")
	r.deps.ScreenshotService.OnConnected()
	r.deps.Hub.BroadcastJSON(ws.Message{Type: "status.update", Payload: r.deps.StatusStore.Get()})
	response.OK(w, controllerConnectResponse{Type: ctrlType})
}

// handleControllerDisconnect disconnects the current controller.
//
// @Summary Disconnect controller
// @Description Stops screenshots and disconnects the active controller. Broadcasts status.update with controller=disconnected.
// @ID disconnectController
// @Tags controller
// @Produce json
// @Success 200 {object} response.Envelope "data is always null"
// @Router /api/controller/disconnect [post]
func (r *router) handleControllerDisconnect(w http.ResponseWriter, _ *http.Request) {
	controllerLog.Info().Msg("disconnect request")
	r.deps.ScreenshotService.Stop()
	r.deps.ControllerService.Disconnect()
	r.deps.ScreenshotService.OnDisconnected()
	r.deps.StatusStore.SetController("disconnected")
	r.deps.Hub.BroadcastJSON(ws.Message{Type: "status.update", Payload: r.deps.StatusStore.Get()})
	controllerLog.Info().Str("status", "disconnected").Msg("controller disconnected")
	response.OK(w, nil)
}

func orDefault(val, fallback string) string {
	if val == "" {
		return fallback
	}
	return val
}

// handleGetControllerMethods lists the methods supported by a controller type.
//
// @Summary List controller methods
// @Description Returns selectable method values for the requested method group. Unknown groups return an empty list.
// @ID getControllerMethods
// @Tags controller
// @Produce json
// @Param method_type query string false "Method group" Enums(adb_screencap,adb_input,window_screencap,win32_input,gamepad_type)
// @Success 200 {object} response.EnvelopeG[[]maaservice.ControllerMethod]
// @Router /api/controller/methods [get]
func (r *router) handleGetControllerMethods(w http.ResponseWriter, req *http.Request) {
	methodType := req.URL.Query().Get("method_type")

	methods := r.deps.ControllerService.ControllerMethod(maaservice.MethodType(methodType))
	response.OK(w, methods)
}

func containsOrRegexMatch(value, pattern string) bool {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		return true
	}

	matcher, err := compileDesktopFilter(pattern)
	if err != nil {
		controllerLog.Warn().Err(err).Str("pattern", pattern).Msg("invalid desktop filter pattern, fallback to plain contains")
		return value == pattern || strings.Contains(value, pattern)
	}

	return matcher(value)
}

func compileDesktopFilter(pattern string) (func(string) bool, error) {
	tokens := splitDesktopFilter(pattern)
	matcher, next, err := parseDesktopOrExpr(tokens, 0)
	if err != nil {
		return nil, err
	}
	if next != len(tokens) {
		return nil, fmt.Errorf("unexpected token %q", tokens[next])
	}
	return matcher, nil
}

func parseDesktopOrExpr(tokens []string, index int) (func(string) bool, int, error) {
	left, next, err := parseDesktopAndExpr(tokens, index)
	if err != nil {
		return nil, index, err
	}

	for next < len(tokens) && strings.EqualFold(tokens[next], "or") {
		right, afterRight, parseErr := parseDesktopAndExpr(tokens, next+1)
		if parseErr != nil {
			return nil, index, parseErr
		}
		prev := left
		left = func(value string) bool {
			return prev(value) || right(value)
		}
		next = afterRight
	}

	return left, next, nil
}

func parseDesktopAndExpr(tokens []string, index int) (func(string) bool, int, error) {
	left, next, err := parseDesktopPrimary(tokens, index)
	if err != nil {
		return nil, index, err
	}

	for next < len(tokens) && strings.EqualFold(tokens[next], "and") {
		right, afterRight, parseErr := parseDesktopPrimary(tokens, next+1)
		if parseErr != nil {
			return nil, index, parseErr
		}
		prev := left
		left = func(value string) bool {
			return prev(value) && right(value)
		}
		next = afterRight
	}

	return left, next, nil
}

func parseDesktopPrimary(tokens []string, index int) (func(string) bool, int, error) {
	if index >= len(tokens) {
		return nil, index, fmt.Errorf("missing operand")
	}

	token := tokens[index]
	if token == "(" {
		matcher, next, err := parseDesktopOrExpr(tokens, index+1)
		if err != nil {
			return nil, index, err
		}
		if next >= len(tokens) || tokens[next] != ")" {
			return nil, index, fmt.Errorf("missing closing parenthesis")
		}
		return matcher, next + 1, nil
	}

	if token == ")" {
		return nil, index, fmt.Errorf("unexpected closing parenthesis")
	}

	if strings.EqualFold(token, "and") || strings.EqualFold(token, "or") {
		return nil, index, fmt.Errorf("unexpected operator %q", token)
	}

	matcher, err := compileDesktopTerm(token)
	if err != nil {
		return nil, index, err
	}
	return matcher, index + 1, nil
}

func compileDesktopTerm(token string) (func(string) bool, error) {
	term := strings.TrimSpace(token)
	if term == "" {
		return nil, fmt.Errorf("empty term")
	}

	re, err := regexp.Compile(term)
	if err != nil {
		return nil, fmt.Errorf("compile regex %q: %w", term, err)
	}

	return func(value string) bool {
		return value == term || strings.Contains(value, term) || re.MatchString(value)
	}, nil
}

func splitDesktopFilter(pattern string) []string {
	var tokens []string
	var current strings.Builder
	var escaped bool
	var inCharClass bool

	flush := func() {
		if current.Len() == 0 {
			return
		}
		tokens = append(tokens, current.String())
		current.Reset()
	}

	for _, r := range pattern {
		switch {
		case escaped:
			current.WriteRune(r)
			escaped = false
		case r == '\\':
			current.WriteRune(r)
			escaped = true
		case inCharClass:
			current.WriteRune(r)
			if r == ']' {
				inCharClass = false
			}
		case r == '[':
			current.WriteRune(r)
			inCharClass = true
		case r == '(' || r == ')':
			flush()
			tokens = append(tokens, string(r))
		case unicode.IsSpace(r):
			flush()
		default:
			current.WriteRune(r)
		}
	}

	flush()
	return mergeDesktopOperatorTokens(tokens)
}

func mergeDesktopOperatorTokens(tokens []string) []string {
	merged := make([]string, 0, len(tokens))
	for i := 0; i < len(tokens); i++ {
		if i+2 < len(tokens) && isDesktopOperatorWord(tokens[i]) && isDesktopOperatorWord(tokens[i+1]) && isDesktopOperatorWord(tokens[i+2]) {
			candidate := tokens[i] + tokens[i+1] + tokens[i+2]
			if strings.EqualFold(candidate, "and") || strings.EqualFold(candidate, "or") {
				merged = append(merged, candidate)
				i += 2
				continue
			}
		}
		merged = append(merged, tokens[i])
	}
	return merged
}

func isDesktopOperatorWord(token string) bool {
	if token == "" {
		return false
	}
	for _, r := range token {
		if !unicode.IsLetter(r) {
			return false
		}
	}
	return len(token) == 1
}
