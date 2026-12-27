package response

import (
	"encoding/json"
	"net/http"
)

// Envelope is the unified HTTP response payload.
type Envelope struct {
	Succeed bool   `json:"succeed"`
	Msg     string `json:"msg"`
	Data    any    `json:"data"`
}

// EnvelopeG is the typed form of Envelope. It is never used at runtime; it
// exists so swag can generate a precise schema for the "data" field in
// OpenAPI documentation.
type EnvelopeG[T any] struct {
	Succeed bool   `json:"succeed" example:"true"`
	Msg     string `json:"msg" example:"ok"`
	Data    T      `json:"data"`
}

func JSON(w http.ResponseWriter, status int, payload Envelope) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func OK(w http.ResponseWriter, data any) {
	JSON(w, http.StatusOK, Envelope{
		Succeed: true,
		Msg:     "ok",
		Data:    data,
	})
}

func OKWithMsg(w http.ResponseWriter, data any, msg string) {
	JSON(w, http.StatusOK, Envelope{
		Succeed: true,
		Msg:     msg,
		Data:    data,
	})
}

func Fail(w http.ResponseWriter, status int, msg string) {
	JSON(w, status, Envelope{
		Succeed: false,
		Msg:     msg,
		Data:    nil,
	})
}
