package main

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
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
		logFile, err = initLogFile(filepath.Join(getCwd(), ".maa", "MaaDebugger.log"))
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

	cfgStore := configstore.New(getCwd())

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
	channel := getenv("MAADBG_CHANNEL", "github")          // npm | pypi | github TODO: const enum
	channelManager := getenv("MAADBG_CHANNEL_MANAGER", "") // like npm pnpm yarn pip and so on
	channelLibPath := getenv("MAADBG_CHANNEL_LIB_PATH", "")

	// Load Maa
	loadMaaFramework(devMode, argPath, channel, channelLibPath)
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
	host := getenv("MAADBG_HOST", DEFAULT_HOST)
	if v, ok := parsed.String("host"); ok && v != "" {
		host = v
	}
	portArg, err := strconv.Atoi(getenv("MAADBG_PORT", strconv.Itoa(DEFAULT_PORT)))
	if err != nil {
		portArg = DEFAULT_PORT
	}
	if v, ok := parsed.Int("port"); ok {
		portArg = v
	}
	port := resolvePort(host, portArg)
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
		openBrowser("http://" + addr)
	}

	fmt.Fprintf(console.ColorableStdout(), "%s Version: %s\n",
		console.Styled(console.Bold+console.BrightCyan, "MaaDebugger"),
		console.Styled(console.BrightGreen, buildinfo.Version))
	fmt.Fprintf(console.ColorableStdout(), "%s %s\n",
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
func loadMaaFramework(devMode bool, argPath string, channel string, channelPath string) {
	exePath, err := os.Executable()
	if err != nil {
		log.Fatal().Err(err).Msg("Fail to run `os.Executable`.")
	}

	exePath = filepath.Dir(exePath)
	root := filepath.Join(exePath, "bin")
	// if in devMode, set the root as the cwd instead of the exe absolutely path.
	if devMode {
		root = filepath.Dir(getCwd())
		root = filepath.Join(root, "bin")
	}

	// argPath > envPath > channelPath
	libPath := ""
	if channel != "" && channelPath != "" {
		libPath = channelPath
	}
	if envPath := getenv("MAAFW_BINARY_PATH", ""); envPath != "" {
		libPath = envPath
	}
	if argPath != "" {
		libPath = argPath
	}
	if libPath == "" {
		libPath = root
	}

	// Load Maa
	cfgPath := filepath.Join(getCwd(), ".maa")
	if err := maa.Init(maa.WithDebugMode(true), maa.WithLibDir(libPath)); err != nil {
		log.Fatal().Err(err).Msg("maa init failed")
		os.Exit(1)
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
		console.Styled(console.Bold+console.BrightCyan, "MaaDebugger has been stopped. See you next time!"))
	fmt.Fprintf(out, "MaaDebugger Github Repository URL: %s\n",
		console.Styled(console.Bold, "https://github.com/MaaXYZ/MaaDebugger"))

	// 关闭所有 WebSocket 连接
	hub.Close()

	// 立即关闭 HTTP server，不等待活跃连接
	if err := srv.Close(); err != nil {
		log.Error().Err(err).Msg("server close failed")
	}

	log.Info().Msg("server stopped")
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		log.Warn().Err(err).Str("url", url).Msg("failed to open browser")
	}

}

func resolvePort(host string, flagPort int) int {
	const basePort = 8011
	const maxAttempts = 100

	if flagPort > 0 {
		return flagPort
	}

	for i := range maxAttempts {
		p := basePort + i
		if isPortAvailable(host, p) {
			if i > 0 {
				log.Info().Int("port", p).Msg("default port 8011 occupied, using alternative")
			}
			return p
		}
	}
	log.Fatal().
		Int("from", basePort).
		Int("to", basePort+maxAttempts-1).
		Msg("no available port found")
	return 0
}

func isPortAvailable(host string, port int) bool {
	ln, err := net.Listen("tcp", fmt.Sprintf("%s:%d", host, port))
	if err != nil {
		return false
	}
	ln.Close()
	return true
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
func getCwd() string {
	cwd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return cwd
}
