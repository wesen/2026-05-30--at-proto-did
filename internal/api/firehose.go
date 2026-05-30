package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"atproto-did-explorer/internal/firehose"
	"github.com/gorilla/websocket"
)

// FirehoseManager manages firehose subscriptions per WebSocket connection.
type FirehoseManager struct {
	mu      sync.Mutex
	sub     *firehose.Subscriber
	running bool
}

func NewFirehoseManager() *FirehoseManager {
	return &FirehoseManager{}
}

func (fm *FirehoseManager) Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		upgrader := websocketUpgrader()
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			fmt.Printf("WebSocket upgrade error: %v\n", err)
			return
		}
		defer conn.Close()

		fm.mu.Lock()
		if fm.running {
			fm.mu.Unlock()
			conn.WriteJSON(map[string]string{"error": "firehose already running"})
			return
		}

		sub := firehose.NewSubscriber("https://bsky.network")
		fm.sub = sub
		fm.running = true
		fm.mu.Unlock()

		defer func() {
			sub.Stop()
			fm.mu.Lock()
			fm.running = false
			fm.mu.Unlock()
		}()

		ctx := r.Context()
		ch, err := sub.Subscribe(ctx)
		if err != nil {
			conn.WriteJSON(map[string]string{"error": err.Error()})
			return
		}

		// Send events to the WebSocket client
		for evt := range ch {
			if err := conn.WriteJSON(evt); err != nil {
				return
			}
		}
	}
}

func websocketUpgrader() *websocket.Upgrader {
	return &websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true // Allow all origins for development
		},
	}
}

func (fm *FirehoseManager) Status() map[string]interface{} {
	fm.mu.Lock()
	defer fm.mu.Unlock()
	return map[string]interface{}{
		"running": fm.running,
	}
}

// FirehoseStatusHandler returns the current firehose status.
func FirehoseStatusHandler(fm *FirehoseManager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(fm.Status())
	}
}
