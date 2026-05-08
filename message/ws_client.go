package message

import (
	"context"
	"crypto/md5"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	defaultWSAddr     = "wss://message-api.pinduoduo.com"
	heartbeatInterval = 5 * time.Second
	sessionTimeout    = 3 * time.Minute
	reconnectInterval = 30 * time.Second
	maxReconnects     = 10
	heartbeatVersion  = "1.1.6"
)

// WsClient is a WebSocket client for the PDD message server.
// Call Connect to establish the connection, Close to shut it down.
type WsClient struct {
	addr         string
	clientID     string
	clientSecret string
	handler      MessageHandler

	mu         sync.Mutex
	conn       *websocket.Conn
	online     bool
	cancelConn context.CancelFunc
	lastHB     time.Time
	reconnectN int
}

// NewWsClient creates a client using the default PDD message server address.
func NewWsClient(clientID, clientSecret string, handler MessageHandler) *WsClient {
	return NewWsClientWithAddress(defaultWSAddr, clientID, clientSecret, handler)
}

// NewWsClientWithAddress creates a client pointing at a custom server address.
func NewWsClientWithAddress(addr, clientID, clientSecret string, handler MessageHandler) *WsClient {
	return &WsClient{
		addr:         addr,
		clientID:     clientID,
		clientSecret: clientSecret,
		handler:      handler,
	}
}

// Connect establishes the WebSocket connection and starts background goroutines.
// It is idempotent — calling Connect on an already-online client is a no-op.
func (w *WsClient) Connect() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.online {
		return nil
	}
	u := w.buildURL()
	conn, _, err := websocket.DefaultDialer.Dial(u, nil)
	if err != nil {
		return fmt.Errorf("ws dial: %w", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	w.cancelConn = cancel
	w.conn = conn
	w.online = true
	w.lastHB = time.Now()
	go w.readLoop(ctx)
	go w.heartbeatLoop(ctx)
	go w.watchdogLoop(ctx)
	return nil
}

// Close stops all background goroutines and closes the connection.
func (w *WsClient) Close() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.cancelConn != nil {
		w.cancelConn()
		w.cancelConn = nil
	}
	if w.conn != nil {
		w.conn.Close()
	}
	w.online = false
}

// IsOnline reports whether the client is currently connected.
func (w *WsClient) IsOnline() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.online
}

// buildURL constructs the WebSocket URL with MD5-base64 authentication.
// Format: wss://host/message/{clientId}/{timestamp}/{base64(md5(clientId+timestamp+clientSecret))}
func (w *WsClient) buildURL() string {
	ts := fmt.Sprintf("%d", time.Now().UnixMilli())
	raw := md5.Sum([]byte(w.clientID + ts + w.clientSecret))
	sig := base64.StdEncoding.EncodeToString(raw[:])
	return fmt.Sprintf("%s/message/%s/%s/%s", w.addr, w.clientID, ts, sig)
}

func (w *WsClient) readLoop(_ context.Context) {
	for {
		_, data, err := w.conn.ReadMessage()
		if err != nil {
			w.setOffline()
			return
		}
		var sm ServerMessage
		if err := json.Unmarshal(data, &sm); err != nil {
			continue
		}
		w.handleServerMessage(&sm)
	}
}

func (w *WsClient) handleServerMessage(sm *ServerMessage) {
	switch sm.CommandType {
	case CommandHeartBeat:
		w.mu.Lock()
		w.lastHB = time.Now()
		w.mu.Unlock()
		ack := &AckMessage{
			ID:          sm.ID,
			CommandType: CommandHeartBeat,
			Time:        time.Now().UnixMilli(),
			SendTime:    sm.Time,
		}
		if err := w.sendJSON(ack); err != nil {
			w.setOffline()
			return
		}

	case CommandCommon:
		if sm.Message == nil {
			return
		}
		if err := w.handler.OnMessage(sm.Message); err != nil {
			fail := &AckMessage{
				ID:          sm.ID,
				CommandType: CommandFail,
				Time:        time.Now().UnixMilli(),
				SendTime:    sm.Time,
				FailReason:  err.Error(),
			}
			if err := w.sendJSON(fail); err != nil {
				w.setOffline()
				return
			}
			return
		}
		ack := &AckMessage{
			ID:          sm.ID,
			CommandType: CommandAck,
			Time:        time.Now().UnixMilli(),
			SendTime:    sm.Time,
		}
		if err := w.sendJSON(ack); err != nil {
			w.setOffline()
			return
		}

	case CommandFail:
		ack := &AckMessage{
			ID:          sm.ID,
			CommandType: CommandAck,
			Time:        time.Now().UnixMilli(),
		}
		if err := w.sendJSON(ack); err != nil {
			w.setOffline()
			return
		}
	}
}

func (w *WsClient) heartbeatLoop(ctx context.Context) {
	ticker := time.NewTicker(heartbeatInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			hb := &HeartBeatMessage{
				ID:          time.Now().UnixMilli(),
				CommandType: CommandHeartBeat,
				Time:        time.Now().UnixMilli(),
				Version:     heartbeatVersion,
			}
			if err := w.sendJSON(hb); err != nil {
				w.setOffline() // mark offline immediately on write failure
				return
			}
		}
	}
}

func (w *WsClient) watchdogLoop(ctx context.Context) {
	ticker := time.NewTicker(reconnectInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.mu.Lock()
			timedOut := time.Since(w.lastHB) > sessionTimeout
			n := w.reconnectN
			w.mu.Unlock()
			if timedOut && n < maxReconnects {
				w.reconnect()
			}
		}
	}
}

func (w *WsClient) reconnect() {
	w.mu.Lock()
	if w.conn != nil {
		w.conn.Close()
	}
	w.online = false
	w.reconnectN++
	w.mu.Unlock()

	if err := w.Connect(); err == nil {
		w.mu.Lock()
		w.reconnectN = 0
		w.mu.Unlock()
	}
}

func (w *WsClient) setOffline() {
	w.mu.Lock()
	w.online = false
	if w.cancelConn != nil {
		w.cancelConn()
		w.cancelConn = nil
	}
	w.mu.Unlock()
}

func (w *WsClient) sendJSON(v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.conn.WriteMessage(websocket.TextMessage, data)
}
