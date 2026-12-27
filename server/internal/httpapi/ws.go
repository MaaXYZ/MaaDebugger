package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/MaaXYZ/MaaDebugger/internal/ws"
)

func (r *router) registerWS(mux *http.ServeMux) {
	mux.HandleFunc("GET /ws", r.handleWS)
}

func (r *router) handleWS(w http.ResponseWriter, req *http.Request) {
	conn, err := r.upgrader.Upgrade(w, req, nil)
	if err != nil {
		return
	}

	client := r.deps.Hub.Register(conn)

	client.SendJSON(ws.Message{
		Type:    "status.update",
		Payload: r.deps.StatusStore.Get(),
	})

	go func() {
		defer r.deps.Hub.Remove(client)

		for {
			_, payload, err := conn.ReadMessage()
			if err != nil {
				return
			}

			var msg ws.Message
			if err := json.Unmarshal(payload, &msg); err != nil {
				continue
			}

			if msg.Type == "status.subscribe" {
				client.SendJSON(ws.Message{
					Type:    "status.update",
					Payload: r.deps.StatusStore.Get(),
				})
			}
		}
	}()
}
