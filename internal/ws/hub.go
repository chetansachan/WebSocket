package ws

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"

	"websocket-chat/internal/store"
)

type Store interface {
	JoinRoom(ctx context.Context, roomID uuid.UUID, userName string) (store.RoomSummary, error)
	SaveMessage(ctx context.Context, roomID uuid.UUID, senderName string, body string) (store.Message, error)
	ListRecentMessages(ctx context.Context, roomID uuid.UUID, limit int) ([]store.Message, error)
}

type Manager struct {
	store  Store
	logger *slog.Logger
	mu     sync.Mutex
	hubs   map[uuid.UUID]*Hub
}

func NewManager(store Store, logger *slog.Logger) *Manager {
	return &Manager{
		store:  store,
		logger: logger,
		hubs:   make(map[uuid.UUID]*Hub),
	}
}

func (m *Manager) Hub(roomID uuid.UUID) *Hub {
	m.mu.Lock()
	defer m.mu.Unlock()

	hub, ok := m.hubs[roomID]
	if ok {
		return hub
	}

	hub = NewHub(roomID, m.store, m.logger)
	m.hubs[roomID] = hub
	go hub.Run()
	return hub
}

type Hub struct {
	roomID     uuid.UUID
	store      Store
	logger     *slog.Logger
	register   chan *Client
	unregister chan *Client
	inbound    chan inboundMessage
	clients    map[*Client]bool
}

type inboundMessage struct {
	client *Client
	body   string
}

type outboundEvent struct {
	Type      string          `json:"type"`
	RoomID    uuid.UUID       `json:"room_id"`
	Sender    string          `json:"sender,omitempty"`
	Body      string          `json:"body,omitempty"`
	Message   *store.Message  `json:"message,omitempty"`
	Messages  []store.Message `json:"messages,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
}

func NewHub(roomID uuid.UUID, store Store, logger *slog.Logger) *Hub {
	return &Hub{
		roomID:     roomID,
		store:      store,
		logger:     logger,
		register:   make(chan *Client),
		unregister: make(chan *Client),
		inbound:    make(chan inboundMessage, 64),
		clients:    make(map[*Client]bool),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
			h.sendHistory(client)
			h.broadcast(outboundEvent{
				Type:      "user_joined",
				RoomID:    h.roomID,
				Sender:    client.userName,
				CreatedAt: time.Now().UTC(),
			})

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
				h.broadcast(outboundEvent{
					Type:      "user_left",
					RoomID:    h.roomID,
					Sender:    client.userName,
					CreatedAt: time.Now().UTC(),
				})
			}

		case incoming := <-h.inbound:
			h.persistAndBroadcast(incoming)
		}
	}
}

func (h *Hub) sendHistory(client *Client) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	messages, err := h.store.ListRecentMessages(ctx, h.roomID, 50)
	if err != nil {
		h.logger.Error("load message history", "room_id", h.roomID, "error", err)
		return
	}

	client.sendEvent(outboundEvent{
		Type:      "history",
		RoomID:    h.roomID,
		Messages:  messages,
		CreatedAt: time.Now().UTC(),
	})
}

func (h *Hub) persistAndBroadcast(incoming inboundMessage) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	message, err := h.store.SaveMessage(ctx, h.roomID, incoming.client.userName, incoming.body)
	if err != nil {
		h.logger.Error("save message", "room_id", h.roomID, "error", err)
		incoming.client.sendEvent(outboundEvent{
			Type:      "error",
			RoomID:    h.roomID,
			Body:      "message could not be saved",
			CreatedAt: time.Now().UTC(),
		})
		return
	}

	h.broadcast(outboundEvent{
		Type:      "message",
		RoomID:    h.roomID,
		Sender:    incoming.client.userName,
		Message:   &message,
		CreatedAt: message.CreatedAt,
	})
}

func (h *Hub) broadcast(event outboundEvent) {
	for client := range h.clients {
		select {
		case client.send <- event:
		default:
			delete(h.clients, client)
			close(client.send)
		}
	}
}
