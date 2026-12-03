package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"websocket-chat/internal/service"
	"websocket-chat/internal/ws"
)

type RouterConfig struct {
	Logger      *slog.Logger
	RoomService *service.RoomService
	WSManager   *ws.Manager
}

func NewRouter(cfg RouterConfig) http.Handler {
	handler := &Handler{
		logger:      cfg.Logger,
		roomService: cfg.RoomService,
		wsManager:   cfg.WSManager,
	}

	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(30 * time.Second))

	router.Get("/", handler.HomePage)
	router.Get("/direct", handler.DirectPage)
	router.Get("/group", handler.GroupPage)
	router.Get("/chat", handler.ChatPage)
	router.Get("/healthz", handler.Health)

	router.Route("/api/v1", func(r chi.Router) {
		r.Post("/rooms/direct", handler.CreateDirectRoom)
		r.Post("/rooms/{roomID}/join", handler.JoinRoom)
		r.Post("/groups/join", handler.JoinGroup)
	})

	router.Get("/ws/rooms/{roomID}", handler.ConnectWebSocket)

	return router
}
