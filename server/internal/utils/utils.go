package utils

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"runtime"

	"github.com/rs/zerolog/log"
)

func OpenBrowser(url string) {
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

func ResolvePort(host string, flagPort int) int {
	const basePort = 8011
	const maxAttempts = 100

	if flagPort > 0 {
		return flagPort
	}

	for i := range maxAttempts {
		p := basePort + i
		if IsAvailablePort(host, p) {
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

func IsAvailablePort(host string, port int) bool {
	ln, err := net.Listen("tcp", fmt.Sprintf("%s:%d", host, port))
	if err != nil {
		return false
	}
	ln.Close()
	return true
}

func Getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func GetCwd() string {
	cwd, err := os.Getwd()
	if err != nil {
		log.Fatal().Err(err).Msg("fail to get cwd")
	}
	return cwd
}

// return the path is an exist dir or not
func IsDir(path string) bool {
	stat, err := os.Stat(path)
	if err != nil {
		return false
	}
	return stat.IsDir()
}
