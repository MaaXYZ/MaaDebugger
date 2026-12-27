// HTTP API for the MaaDebugger local debugging service.
//
// @title       MaaDebugger API
// @version     2.0.0
// @description HTTP API of the MaaDebugger local debugging service, intended for the web frontend and LLM tooling.
// @description Every /api response uses a uniform envelope: {"succeed": boolean, "msg": string, "data": T}. On failure, succeed=false and data=null.
// @description Some write operations are asynchronous: the HTTP call returns immediately and the outcome is broadcast over WebSocket. Task results arrive as a task.completed message rather than in the HTTP response.
// @description The WebSocket upgrade endpoint GET /ws cannot be described by OpenAPI 3.1 and is therefore omitted from paths. After connecting, the server pushes messages such as status.update, task.completed, screenshot.error, and agent.update.
// @description No authentication is configured; the service is intended to bind localhost only.
// @servers.url /
// @tag.name internal
// @tag.description Build info, runtime status, and release channel
// @tag.name system
// @tag.description System capabilities and UI locale
// @tag.name config
// @tag.description Persistent key-value configuration
// @tag.name controller
// @tag.description Controller detection, connection, and capability queries
// @tag.name path
// @tag.description Local path existence checks
// @tag.name interface
// @tag.description MaaInterface project file parsing
// @tag.name resource
// @tag.description Resource bundle loading
// @tag.name pipeline
// @tag.description Static pipeline checks
// @tag.name task
// @tag.description Task execution, node data, and runtime images
// @tag.name agent
// @tag.description Agent client management
// @tag.name screenshot
// @tag.description Screenshot stream control and frame access
// @tag.name maintenance
// @tag.description Maintenance operations such as cache cleanup
// @tag.name update
// @tag.description Version update checks
// @tag.name meta
// @tag.description The OpenAPI document itself
package main

import (
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	maa "github.com/MaaXYZ/maa-framework-go/v4"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/MaaXYZ/MaaDebugger/internal/buildinfo"
	"github.com/MaaXYZ/MaaDebugger/internal/cliargs"
	"github.com/MaaXYZ/MaaDebugger/internal/configstore"
	"github.com/MaaXYZ/MaaDebugger/internal/console"
	"github.com/MaaXYZ/MaaDebugger/internal/httpapi"
	"github.com/MaaXYZ/MaaDebugger/internal/logger"
	"github.com/MaaXYZ/MaaDebugger/internal/maaservice"
	"github.com/MaaXYZ/MaaDebugger/internal/state"
	"github.com/MaaXYZ/MaaDebugger/internal/updater"
	"github.com/MaaXYZ/MaaDebugger/internal/utils"
	"github.com/MaaXYZ/MaaDebugger/internal/ws"
)

const DEFAULT_HOST = "localhost"
const DEFAULT_PORT = 8011
const LOG_ROTATE_MAX_BYTES int64 = 10 * 1024 * 1024

type selectiveLevelWriter struct {
	file      zerolog.LevelWriter
	stdout    zerolog.LevelWriter
	stdoutMin zerolog.Level
}

func (w selectiveLevelWriter) Write(p []byte) (int, error) {
	if w.file != nil {
		return w.file.Write(p)
	}
	if w.stdout != nil {
		return w.stdout.Write(p)
	}
	return len(p), nil
}

func (w selectiveLevelWriter) WriteLevel(level zerolog.Level, p []byte) (int, error) {
	n := len(p)
	var err error
	if w.file != nil {
		n, err = w.file.WriteLevel(level, p)
	}
	if w.stdout != nil && level >= w.stdoutMin {
		if _, stdoutErr := w.stdout.WriteLevel(level, p); stdoutErr != nil && err == nil {
			err = stdoutErr
		}
	}
	return n, err
}

func main() {
	zerolog.TimeFieldFormat = time.RFC3339Nano

	parser := cliargs.New("MaaDebugger", "The Offical Github repo: https://github.com/MaaXYZ/MaaDebugger")
	parser.AddInt("port", "p", "server port (default: auto-detect from 8011)", 0, false)
	parser.AddString("host", "H", "service host", "", false)
	parser.AddString("lib-path", "b", "path to maa framework binary", "", false)
	parser.AddBool("dev", "D", "Enable Dev Mode.", false)
	parser.AddBool("log-file", "L", "Enable file logging to .maa/MaaDebugger.log", false)
	parser.AddBool("log-stdout", "S", "Enable stdout logging for all levels", false)

	parsed, err := parser.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		fmt.Fprintln(os.Stderr)
		fmt.Fprintln(os.Stderr, parser.Help())
		os.Exit(2)
	}
	logToFile, _ := parsed.Bool("log-file")
	logStdoutAll, _ := parsed.Bool("log-stdout")

	var fileWriter zerolog.LevelWriter
	var logFile *os.File
	if logToFile {
		logFile, err = initLogFile(filepath.Join(utils.GetCwd(), ".maa", "MaaDebugger.log"))
		if err != nil {
			fmt.Fprintln(os.Stderr, "failed to initialize log file:", err)
			os.Exit(1)
		}
		defer logFile.Close()
		fileWriter = zerolog.MultiLevelWriter(logFile)
	}

	stdoutMinLevel := zerolog.ErrorLevel
	if logStdoutAll {
		stdoutMinLevel = zerolog.TraceLevel
	}
	errorConsoleWriter := zerolog.ConsoleWriter{
		Out:        console.ColorableStdout(),
		TimeFormat: time.RFC3339,
		NoColor:    !console.Enabled(),
	}
	splitWriter := selectiveLevelWriter{
		file:      fileWriter,
		stdout:    zerolog.MultiLevelWriter(errorConsoleWriter),
		stdoutMin: stdoutMinLevel,
	}
	logger.Init(splitWriter)
	if parsed.HelpRequested {
		fmt.Println(parser.Help())
		return
	}

	statusStore := state.NewStore()
	hub := ws.NewHub()
	ctrlService := maaservice.NewControllerService()
	resService := maaservice.NewResourceService(func(path string) {
		// onChange
		hub.BroadcastJSON(ws.Message{Type: "watch.resource.changed", Payload: map[string]string{"path": path}})
	}, func(err error) {
		// onError
		hub.BroadcastJSON(ws.Message{Type: "watch.resource.error", Payload: map[string]string{"reason": err.Error()}})
	})
	agentService := maaservice.NewAgentService(resService)
	screenshotService := maaservice.NewScreenshotService(ctrlService)
	taskerService := maaservice.NewTaskerService(ctrlService, resService, screenshotService, agentService)
	screenshotService.SetOnFrame(func(data []byte) {
		hub.BroadcastBinary(data)
	})
	screenshotService.SetOnError(func(reason string) {
		hub.BroadcastJSON(ws.Message{
			Type:    "screenshot.error",
			Payload: map[string]string{"reason": reason},
		})
	})

	cfgStore := configstore.New(utils.GetCwd())

	// Apply watch enabled state from config
	watchEnabled := false
	watchInterval := 1000
	if v, ok := cfgStore.Get("debugWorkspaceSettings"); ok {
		if m, ok := v.(map[string]any); ok {
			if w, ok := m["watchResourceChange"].(bool); ok {
				watchEnabled = w
			}
			if i, ok := m["watchResourceChangeInterval"].(int); ok {
				watchInterval = i
			}
		}
	}
	resService.SetWatchEnabled(watchEnabled)
	resService.SetWatchInterval(watchInterval)

	// Get args
	devMode, _ := parsed.Bool("dev")
	argPath, _ := parsed.String("lib-path")

	// Set the release channel and channel path
	channel := utils.Getenv("MAADBG_CHANNEL", "github")          // npm | pypi | github TODO: const enum
	channelManager := utils.Getenv("MAADBG_CHANNEL_MANAGER", "") // like npm pnpm yarn pip and so on
	channelLibPath := utils.Getenv("MAADBG_CHANNEL_LIB_PATH", "")

	// Load Maa
	loadMaaFramework(devMode, argPath, channelLibPath)
	defer func() {
		if err := maa.Release(); err != nil {
			log.Error().Err(err).Msg("maa release failed")
		}
	}()
	defer screenshotService.Stop()
	defer agentService.DisconnectAll()
	defer cfgStore.Close()

	router := httpapi.NewRouter(httpapi.Dependencies{
		StatusStore:       statusStore,
		Hub:               hub,
		ControllerService: ctrlService,
		ResourceService:   resService,
		TaskerService:     taskerService,
		AgentService:      agentService,
		ScreenshotService: screenshotService,
		ConfigStore:       cfgStore,
		Channel:           channel,
	})

	// Arg > env > DEFAULT
	host := utils.Getenv("MAADBG_HOST", DEFAULT_HOST)
	if v, ok := parsed.String("host"); ok && v != "" {
		host = v
	}
	portArg, err := strconv.Atoi(utils.Getenv("MAADBG_PORT", strconv.Itoa(DEFAULT_PORT)))
	if err != nil {
		portArg = DEFAULT_PORT
	}
	if v, ok := parsed.Int("port"); ok {
		portArg = v
	}
	port := utils.ResolvePort(host, portArg)
	addr := host + ":" + strconv.Itoa(port)

	srv := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Info().Str("http", "http://"+addr).Str("ws", "ws://"+addr+"/ws").Msg("Go service started")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("server listen failed")
		}
	}()

	if !devMode {
		utils.OpenBrowser("http://" + addr)
	}

	out := console.ColorableStdout()
	fmt.Fprintf(out, "%s%s\n",
		console.Styled(console.BrightCyan, "MaaDebugger Version: "),
		console.Styled(console.BrightGreen, buildinfo.Version))
	fmt.Fprintf(out, "%s %s\n",
		console.Styled(console.Bold+console.White, "MaaDebugger is available on"),
		console.Styled(console.Bold+console.Underln, "http://"+addr))

	// Auto check for updates on startup (async, non-blocking, with cooldown)
	go func() {
		if _, err := updater.AutoCheckUpdate(cfgStore, updater.CheckOptions{
			Nightly:           updater.IsNightlyBuild(channel, buildinfo.Version),
			IncludePreRelease: updater.LoadIncludePreRelease(cfgStore),
			Channel:           channel,
			ChannelManager:    channelManager,
		}); err != nil {
			log.Warn().Err(err).Msg("startup update check failed")
		}
	}()

	waitForShutdown(srv, hub)
}

// Load Maa Lib
func loadMaaFramework(devMode bool, argPath string, channelPath string) {
	exePath, err := os.Executable()
	if err != nil {
		log.Fatal().Err(err).Msg("Fail to run `os.Executable`.")
	}

	exePath = filepath.Dir(exePath)
	binPath := filepath.Join(exePath, "bin")
	// In devMode, use the cwd instead of the executable's absolute path as the binPath.
	if devMode {
		binPath = filepath.Join(utils.GetCwd(), "bin")
	}

	// argPath > envPath > channelPath > binPath
	libPath := binPath
	if argPath != "" {
		libPath = argPath
	} else if envPath := utils.Getenv("MAAFW_BINARY_PATH", ""); envPath != "" {
		libPath = envPath
	} else if channelPath != "" {
		libPath = channelPath
	}

	if !utils.IsDir(libPath) {
		log.Fatal().Str("libPath", libPath).Msg("libPath does not exist")
	}

	// Load Maa
	cfgPath := filepath.Join(utils.GetCwd(), ".maa")
	if err := maa.Init(maa.WithDebugMode(true), maa.WithLibDir(libPath)); err != nil {
		log.Fatal().Err(err).Msg("maa init failed")
	}
	if err := maa.ConfigInitOption(cfgPath, "{}"); err != nil {
		log.Warn().
			Str("userPath", cfgPath).
			Err(err).
			Msg("Failed to init toolkit config option")
	} else {
		log.Info().
			Str("userPath", cfgPath).
			Msg("Toolkit config option initialized")
	}
}

func initLogFile(logPath string) (*os.File, error) {
	logDir := filepath.Dir(logPath)
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return nil, fmt.Errorf("create log dir: %w", err)
	}

	if err := rotateLogFile(logPath, LOG_ROTATE_MAX_BYTES); err != nil {
		return nil, err
	}

	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open log file: %w", err)
	}
	return f, nil
}

func rotateLogFile(logPath string, maxBytes int64) error {
	info, err := os.Stat(logPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("stat log file: %w", err)
	}

	if info.Size() <= maxBytes {
		return nil
	}

	bakPath := logPath + ".bak"
	if err := os.Remove(bakPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove old bak log: %w", err)
	}
	if err := os.Rename(logPath, bakPath); err != nil {
		return fmt.Errorf("rotate log file: %w", err)
	}
	return nil
}

func waitForShutdown(srv *http.Server, hub *ws.Hub) {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	// 在 Windows 上通过 npm/pnpm batch 启动时，Ctrl+C 后进程可能随时被杀。
	// 所以必须先打印结束语，再做清理。
	out := console.ColorableStdout()
	fmt.Fprintf(out, "\n%s\n",
		console.Styled(console.BrightCyan, "Thanks for using MaaDebugger! If it helps, a Star would be much appreciated:"))
	fmt.Fprintf(out, "Github Repo: %s\n", console.Styled(console.Underln, "https://github.com/MaaXYZ/MaaDebugger"))

	// 关闭所有 WebSocket 连接
	hub.Close()

	// 立即关闭 HTTP server，不等待活跃连接
	if err := srv.Close(); err != nil {
		log.Error().Err(err).Msg("server close failed")
	}

	log.Info().Msg("server stopped")
}
