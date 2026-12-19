package maaservice

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"
	"unsafe"

	maa "github.com/MaaXYZ/maa-framework-go/v4"
	"github.com/MaaXYZ/maa-framework-go/v4/controller/adb"
	"github.com/MaaXYZ/maa-framework-go/v4/controller/win32"
	"github.com/rs/zerolog"

	"github.com/MaaXYZ/MaaDebugger/internal/logger"
)

var maaServiceLog = logger.For(logger.ComponentMaaService)

type ControllerType string

const (
	ADB       ControllerType = "adb"
	Win32     ControllerType = "win32"
	Gamepad   ControllerType = "gamepad"
	PlayCover ControllerType = "playcover"
	WlRoot    ControllerType = "wlroot"
	Custom    ControllerType = "custom"
)

// ControllerService 管理 MaaFW Controller 实例的生命周期。
type ControllerService struct {
	controller     atomic.Pointer[maa.Controller]
	controllerType ControllerType
}

// NewControllerService 创建一个新的 ControllerService。
func NewControllerService() *ControllerService {
	return &ControllerService{}
}

// ConnectControllerResult 表示连接结果。
type ConnectControllerResult struct {
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

// ConnectAdb 连接 ADB 设备。
func (s *ControllerService) ConnectAdb(
	adbPath, address, screencapMethod, inputMethod, config string,
	option maa.ScreenshotOption,
) ConnectControllerResult {
	maaServiceLog.Info().
		Str("adb_path", adbPath).
		Str("address", address).
		Str("screencap_method", screencapMethod).
		Str("input_method", inputMethod).
		Str("config", config).
		Msg("connect adb request")

	scMethod, err := adb.ParseScreencapMethod(screencapMethod)
	if err != nil {
		maaServiceLog.Warn().Err(err).Str("raw", screencapMethod).Msg("parse adb screencap method failed, using raw uint64")
		v, parseErr := strconv.ParseUint(screencapMethod, 10, 64)
		if parseErr != nil {
			maaServiceLog.Error().Err(parseErr).Str("value", screencapMethod).Msg("invalid screencap method")
			return ConnectControllerResult{Error: fmt.Sprintf("invalid screencap method: %s", screencapMethod)}
		}
		scMethod = adb.ScreencapMethod(v)
	}
	maaServiceLog.Debug().Uint64("screencap_method_parsed", uint64(scMethod)).Msg("screencap method resolved")

	inMethod, err := adb.ParseInputMethod(inputMethod)
	if err != nil {
		maaServiceLog.Warn().Err(err).Str("raw", inputMethod).Msg("parse adb input method failed, using raw uint64")
		v, parseErr := strconv.ParseUint(inputMethod, 10, 64)
		if parseErr != nil {
			maaServiceLog.Error().Err(parseErr).Str("value", inputMethod).Msg("invalid input method")
			return ConnectControllerResult{Error: fmt.Sprintf("invalid input method: %s", inputMethod)}
		}
		inMethod = adb.InputMethod(v)
	}
	maaServiceLog.Debug().Uint64("input_method_parsed", uint64(inMethod)).Msg("input method resolved")

	maaServiceLog.Info().Msg("creating adb controller")
	ctrl, err := maa.NewAdbController(adbPath, address, scMethod, inMethod, config, "")
	if err != nil {
		maaServiceLog.Error().Err(err).Str("address", address).Msg("create adb controller failed")
		return ConnectControllerResult{Error: fmt.Sprintf("create adb controller failed: %v", err)}
	}

	return s.finishConnect(ctrl, ADB, option, maaServiceLog.Info().Str("address", address))
}

// ConnectWin32 连接 Win32 控制器。
func (s *ControllerService) ConnectWin32(
	hwndStr, screencapMethod, mouseMethod, keyboardMethod string,
	option maa.ScreenshotOption,
) ConnectControllerResult {
	maaServiceLog.Info().
		Str("hwnd", hwndStr).
		Str("screencap_method", screencapMethod).
		Str("mouse_method", mouseMethod).
		Str("keyboard_method", keyboardMethod).
		Msg("connect win32 request")

	hwnd, err := parseHwnd(hwndStr)
	if err != nil {
		maaServiceLog.Error().Err(err).Str("hwnd", hwndStr).Msg("invalid hwnd")
		return ConnectControllerResult{Error: fmt.Sprintf("invalid hwnd: %s", hwndStr)}
	}

	scMethod, err := win32.ParseScreencapMethod(screencapMethod)
	if err != nil {
		v, parseErr := strconv.ParseUint(screencapMethod, 10, 64)
		if parseErr != nil {
			maaServiceLog.Error().Err(parseErr).Str("value", screencapMethod).Msg("invalid win32 screencap method")
			return ConnectControllerResult{Error: fmt.Sprintf("invalid screencap method: %s", screencapMethod)}
		}
		scMethod = win32.ScreencapMethod(v)
	}

	mouseM, err := win32.ParseInputMethod(mouseMethod)
	if err != nil {
		v, parseErr := strconv.ParseUint(mouseMethod, 10, 64)
		if parseErr != nil {
			maaServiceLog.Error().Err(parseErr).Str("value", mouseMethod).Msg("invalid win32 mouse method")
			return ConnectControllerResult{Error: fmt.Sprintf("invalid mouse method: %s", mouseMethod)}
		}
		mouseM = win32.InputMethod(v)
	}

	keyboardM, err := win32.ParseInputMethod(keyboardMethod)
	if err != nil {
		v, parseErr := strconv.ParseUint(keyboardMethod, 10, 64)
		if parseErr != nil {
			maaServiceLog.Error().Err(parseErr).Str("value", keyboardMethod).Msg("invalid win32 keyboard method")
			return ConnectControllerResult{Error: fmt.Sprintf("invalid keyboard method: %s", keyboardMethod)}
		}
		keyboardM = win32.InputMethod(v)
	}

	maaServiceLog.Info().Msg("creating win32 controller")
	ctrl, err := maa.NewWin32Controller(hwnd, scMethod, mouseM, keyboardM)
	if err != nil {
		maaServiceLog.Error().Err(err).Str("hwnd", hwndStr).Msg("create win32 controller failed")
		return ConnectControllerResult{Error: fmt.Sprintf("create win32 controller failed: %v", err)}
	}

	return s.finishConnect(ctrl, Win32, option, maaServiceLog.Info().Str("hwnd", hwndStr))
}

// ConnectGamepad 连接 Gamepad 控制器。
func (s *ControllerService) ConnectGamepad(
	hwndStr, screencapMethod, gamepadTypeStr string,
	option maa.ScreenshotOption,
) ConnectControllerResult {
	maaServiceLog.Info().
		Str("hwnd", hwndStr).
		Str("screencap_method", screencapMethod).
		Str("gamepad_type", gamepadTypeStr).
		Msg("connect gamepad request")

	hwnd, err := parseHwnd(hwndStr)
	if err != nil {
		maaServiceLog.Error().Err(err).Str("hwnd", hwndStr).Msg("invalid hwnd")
		return ConnectControllerResult{Error: fmt.Sprintf("invalid hwnd: %s", hwndStr)}
	}

	scMethod, err := win32.ParseScreencapMethod(screencapMethod)
	if err != nil {
		v, parseErr := strconv.ParseUint(screencapMethod, 10, 64)
		if parseErr != nil {
			maaServiceLog.Error().Err(parseErr).Str("value", screencapMethod).Msg("invalid gamepad screencap method")
			return ConnectControllerResult{Error: fmt.Sprintf("invalid screencap method: %s", screencapMethod)}
		}
		scMethod = win32.ScreencapMethod(v)
	}

	gamepadType, err := strconv.ParseInt(gamepadTypeStr, 10, 32)
	if err != nil {
		maaServiceLog.Error().Err(err).Str("value", gamepadTypeStr).Msg("invalid gamepad type")
		return ConnectControllerResult{Error: fmt.Sprintf("invalid gamepad type: %s", gamepadTypeStr)}
	}

	maaServiceLog.Info().Msg("creating gamepad controller")
	ctrl, err := maa.NewGamepadController(hwnd, maa.GamepadType(int32(gamepadType)), scMethod)
	if err != nil {
		maaServiceLog.Error().Err(err).Str("hwnd", hwndStr).Msg("create gamepad controller failed")
		return ConnectControllerResult{Error: fmt.Sprintf("create gamepad controller failed: %v", err)}
	}

	return s.finishConnect(ctrl, Gamepad, option, maaServiceLog.Info().Str("hwnd", hwndStr))
}

// ConnectPlayCover 连接 PlayCover 控制器。
func (s *ControllerService) ConnectPlayCover(
	address, uuid string,
	option maa.ScreenshotOption,
) ConnectControllerResult {
	maaServiceLog.Info().
		Str("address", address).
		Str("uuid", uuid).
		Msg("connect playcover request")

	maaServiceLog.Info().Msg("creating playcover controller")
	ctrl, err := maa.NewPlayCoverController(address, uuid)
	if err != nil {
		maaServiceLog.Error().Err(err).
			Str("address", address).
			Str("uuid", uuid).
			Msg("create playcover controller failed")
		return ConnectControllerResult{Error: fmt.Sprintf("create PlayCover controller failed: %v", err)}
	}

	return s.finishConnect(ctrl, PlayCover, option, maaServiceLog.Info().Str("address", address).Str("uuid", uuid))
}

func (s *ControllerService) ConnectWlRoot(wlrSocketPath string, option maa.ScreenshotOption) ConnectControllerResult {
	wlrSocketPath = strings.TrimSpace(wlrSocketPath)
	if wlrSocketPath == "" {
		return ConnectControllerResult{Error: "socket path is required"}
	}

	maaServiceLog.Info().Str("socket_path", wlrSocketPath).Msg("connect wlroot request")

	maaServiceLog.Info().Msg("creating wlroot controller")
	config, err := json.Marshal(map[string]any{
		"wlr_socket_path":  wlrSocketPath,
		"screencap_method": 1, // MaaLinuxScreencapMethod_Wlr
		"input_method":     1, // MaaLinuxInputMethod_Wlr
	})
	if err != nil {
		return ConnectControllerResult{Error: err.Error()}
	}
	ctrl, err := maa.NewLinuxController(string(config))
	if err != nil {
		maaServiceLog.Error().Err(err).Str("socket_path", wlrSocketPath).Msg("create wlroot controller failed")
		return ConnectControllerResult{Error: fmt.Sprintf("create WlRoot controller failed: %v", err)}
	}

	return s.finishConnect(ctrl, WlRoot, option, maaServiceLog.Info().Str("socket_path", wlrSocketPath))
}

func (s *ControllerService) finishConnect(
	ctrl *maa.Controller,
	controllerType ControllerType,
	option maa.ScreenshotOption,
	event *zerolog.Event,
) ConnectControllerResult {
	if option != nil {
		if err := ctrl.SetScreenshot(option); err != nil {
			ctrl.Destroy()
			return ConnectControllerResult{Error: fmt.Sprintf("set screenshot scaling: %v", err)}
		}
	}
	job, err := ctrl.PostConnect()
	if err != nil {
		ctrl.Destroy()
		return ConnectControllerResult{Error: fmt.Sprintf("post %s connection: %v", controllerType, err)}
	}
	if !job.Wait().Success() || !ctrl.Connected() {
		ctrl.Destroy()
		return ConnectControllerResult{Error: fmt.Sprintf("failed to connect %s controller", controllerType)}
	}

	if old := s.controller.Swap(ctrl); old != nil {
		maaServiceLog.Info().Str("type", string(controllerType)).Msg("destroying previous controller")
		old.Destroy()
	}

	s.controllerType = controllerType
	event.Str("type", string(controllerType)).Msg("controller connected")
	return ConnectControllerResult{Success: true}
}

// Disconnect 断开当前 Controller 连接。
func (s *ControllerService) Disconnect() {
	if old := s.controller.Swap(nil); old != nil {
		maaServiceLog.Info().Str("type", string(s.controllerType)).Msg("disconnecting controller")
		old.Destroy()
		s.controllerType = ""
		maaServiceLog.Info().Msg("controller disconnected")
	} else {
		s.controllerType = ""
		maaServiceLog.Debug().Msg("disconnect called with no active controller")
	}
}

// Connected 返回当前是否已连接。
func (s *ControllerService) Connected() bool {
	ctrl := s.controller.Load()
	if ctrl == nil {
		return false
	}
	return ctrl.Connected()
}

// Controller 返回当前的 Controller 实例（可能为 nil）。
func (s *ControllerService) Controller() *maa.Controller {
	return s.controller.Load()
}

// ControllerType 返回当前 Controller 的类型
func (s *ControllerService) ControllerType() ControllerType {
	return s.controllerType
}

func (s *ControllerService) ControllerMethod(method MethodType) []ControllerMethod {
	switch method {
	case ADBScreencap:
		return adbScreencapMethods
	case ADBInput:
		return adbInputMethods
	case WindowScreencap:
		return windowScreencapMethods
	case Win32Input:
		return win32InputMethods
	case GamepadInput:
		return gamepadInputMethods
	}

	return []ControllerMethod{}
}

// parseHwnd 将 hwnd 字符串解析为 unsafe.Pointer。
// 支持十进制（如 "12345"）和十六进制（如 "0x12345"）格式。
func parseHwnd(s string) (unsafe.Pointer, error) {
	var v uint64
	var err error

	if len(s) > 2 && (s[:2] == "0x" || s[:2] == "0X") {
		v, err = strconv.ParseUint(s[2:], 16, 64)
	} else {
		v, err = strconv.ParseUint(s, 10, 64)
	}

	if err != nil {
		return nil, fmt.Errorf("invalid hwnd %q: %w", s, err)
	}
	return unsafe.Pointer(uintptr(v)), nil
}
