package ws

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"websocket-chat/internal/service"
	"websocket-chat/internal/store"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 2048
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return true
		}

		originURL, err := url.Parse(origin)
		if err != nil {
			return false
		}

		return originURL.Host == r.Host
	},
}

type Client struct {
	hub      *Hub
	conn     *websocket.Conn
	send     chan outboundEvent
	roomID   uuid.UUID
	userName string
}

type inboundPayload struct {
	Type string `json:"type"`
	Body string `json:"body"`
}

func (m *Manager) ServeRoom(w http.ResponseWriter, r *http.Request, roomID uuid.UUID) error {
	userName, err := service.NormalizeUserName(r.URL.Query().Get("user_name"))
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if _, err := m.store.JoinRoom(ctx, roomID, userName); err != nil {
		return err
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return err
	}

	hub := m.Hub(roomID)
	client := &Client{
		hub:      hub,
		conn:     conn,
		send:     make(chan outboundEvent, 32),
		roomID:   roomID,
		userName: userName,
	}

	client.hub.register <- client

	go client.writePump()
	client.readPump()
	return nil
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		var payload inboundPayload
		if err := c.conn.ReadJSON(&payload); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				c.hub.logger.Warn("websocket closed unexpectedly", "room_id", c.roomID, "user_name", c.userName, "error", err)
			}
			return
		}

		body := strings.TrimSpace(payload.Body)
		if payload.Type != "message" || body == "" {
			c.sendEvent(outboundEvent{
				Type:      "error",
				RoomID:    c.roomID,
				Body:      "send JSON like {\"type\":\"message\",\"body\":\"hello\"}",
				CreatedAt: time.Now().UTC(),
			})
			continue
		}

		c.hub.inbound <- inboundMessage{client: c, body: body}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case event, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.conn.WriteJSON(event); err != nil {
				return
			}

		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) sendEvent(event outboundEvent) {
	select {
	case c.send <- event:
	default:
	}
}

func WriteWebSocketError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	message := err.Error()

	switch {
	case errors.Is(err, store.ErrRoomNotFound):
		status = http.StatusNotFound
	case errors.Is(err, store.ErrRoomFull):
		status = http.StatusConflict
		message = "room is full"
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}
