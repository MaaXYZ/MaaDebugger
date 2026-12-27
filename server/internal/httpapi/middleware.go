package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/MaaXYZ/MaaDebugger/internal/response"
)

func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		defer func() {
			if r := recover(); r != nil {
				httpLog.Error().
					Any("panic", r).
					Bytes("stack", debug.Stack()).
					Str("path", req.URL.Path).
					Msg("request panic")
				response.Fail(w, http.StatusInternalServerError, fmt.Sprintf("internal error: %v", r))
			}
		}()
		next.ServeHTTP(w, req)
	})
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		start := time.Now()

		// WebSocket 升级要求底层 ResponseWriter 支持 Hijacker。
		// 包装器可能丢失该接口，导致 /ws 返回 500。
		if req.URL.Path == "/ws" {
			next.ServeHTTP(w, req)
			httpLog.Info().
				Str("method", req.Method).
				Str("path", req.URL.Path).
				Int("status", http.StatusSwitchingProtocols).
				Dur("latency", time.Since(start)).
				Msg("http request")
			return
		}

		var requestBody string
		if isAPIPath(req.URL.Path) && req.Body != nil {
			body, err := io.ReadAll(req.Body)
			if err == nil {
				requestBody = formatLogBody(req.URL.Path, body)
				req.Body = io.NopCloser(bytes.NewReader(body))
			} else {
				requestBody = fmt.Sprintf("[read body failed: %v]", err)
			}
		}

		recvEvt := httpLog.Info().
			Str("method", req.Method).
			Str("path", req.URL.Path)
		if req.URL.RawQuery != "" {
			recvEvt = recvEvt.Str("query", truncateLogField(req.URL.RawQuery, 4096))
		}
		if requestBody != "" {
			recvEvt = recvEvt.Str("request_body", truncateLogField(requestBody, 4096))
		}
		recvEvt.Msg("http request received")

		rw := &statusWriter{
			ResponseWriter: w,
			status:         http.StatusOK,
			captureBody:    shouldCaptureResponseBody(req.URL.Path),
		}
		next.ServeHTTP(rw, req)

		respEvt := httpLog.Info().
			Str("method", req.Method).
			Str("path", req.URL.Path).
			Int("status", rw.status).
			Dur("latency", time.Since(start))
		if rw.captureBody && rw.body.Len() > 0 {
			respEvt = respEvt.Str("response_body", truncateLogField(formatLogBody(req.URL.Path, rw.body.Bytes()), 4096))
		}
		respEvt.Msg("http request completed")
	})
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type,Authorization")
		if req.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, req)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status      int
	captureBody bool
	body        bytes.Buffer
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	if w.captureBody && len(b) > 0 {
		_, _ = w.body.Write(b)
	}
	return w.ResponseWriter.Write(b)
}

func isAPIPath(path string) bool {
	return strings.HasPrefix(path, "/api/")
}

func shouldCaptureResponseBody(path string) bool {
	if !isAPIPath(path) {
		return false
	}
	return !strings.HasPrefix(path, "/api/task/image/")
}

func formatLogBody(path string, body []byte) string {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return ""
	}
	if !looksLikeJSONBody(trimmed) {
		return string(trimmed)
	}
	if shouldSanitizeLogBody(path) && bytes.Contains(bytes.ToLower(trimmed), []byte("raw_image")) {
		return sanitizeAndCompactLogJSON(trimmed)
	}
	return compactLogJSON(trimmed)
}

func compactLogJSON(body []byte) string {
	var compacted bytes.Buffer
	if err := json.Compact(&compacted, body); err == nil {
		return compacted.String()
	}
	return string(body)
}

func sanitizeAndCompactLogJSON(body []byte) string {
	var payload any
	if err := json.Unmarshal(body, &payload); err != nil {
		return string(body)
	}

	sanitizeLogValue(payload)

	sanitized, err := json.Marshal(payload)
	if err != nil {
		return string(body)
	}
	return compactLogJSON(sanitized)
}

func sanitizeLogValue(v any) {
	switch value := v.(type) {
	case map[string]any:
		for key, item := range value {
			if strings.EqualFold(key, "raw_image") {
				value[key] = "[skipped]"
				continue
			}
			sanitizeLogValue(item)
		}
	case []any:
		for _, item := range value {
			sanitizeLogValue(item)
		}
	}
}

func looksLikeJSONBody(body []byte) bool {
	if len(body) < 2 {
		return false
	}
	return (body[0] == '{' && body[len(body)-1] == '}') || (body[0] == '[' && body[len(body)-1] == ']')
}

func shouldSanitizeLogBody(path string) bool {
	return strings.Contains(path, "/controller/connect") || strings.Contains(path, "/task/")
}

func truncateLogField(v string, max int) string {
	if len(v) <= max {
		return v
	}
	return v[:max] + "...(truncated)"
}
