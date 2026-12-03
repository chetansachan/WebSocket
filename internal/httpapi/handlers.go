package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"websocket-chat/internal/service"
	"websocket-chat/internal/store"
	"websocket-chat/internal/ws"
)

type Handler struct {
	logger      *slog.Logger
	roomService *service.RoomService
	wsManager   *ws.Manager
}

type directRoomRequest struct {
	UserName string `json:"user_name"`
}

type groupJoinRequest struct {
	GroupName string `json:"group_name"`
	UserName  string `json:"user_name"`
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) CreateDirectRoom(w http.ResponseWriter, r *http.Request) {
	var request directRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	response, err := h.roomService.CreateDirectRoom(r.Context(), request.UserName)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, response)
}

func (h *Handler) JoinRoom(w http.ResponseWriter, r *http.Request) {
	roomID, err := uuid.Parse(chi.URLParam(r, "roomID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid room id")
		return
	}

	var request directRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	response, err := h.roomService.JoinExistingRoom(r.Context(), roomID, request.UserName)
	if errors.Is(err, store.ErrRoomNotFound) {
		writeError(w, http.StatusNotFound, "room not found")
		return
	}
	if errors.Is(err, store.ErrRoomFull) {
		writeError(w, http.StatusConflict, "room is full")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) JoinGroup(w http.ResponseWriter, r *http.Request) {
	var request groupJoinRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	response, err := h.roomService.JoinGroup(r.Context(), request.GroupName, request.UserName)
	if errors.Is(err, store.ErrRoomFull) {
		writeError(w, http.StatusConflict, "group is full")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) ConnectWebSocket(w http.ResponseWriter, r *http.Request) {
	roomID, err := uuid.Parse(chi.URLParam(r, "roomID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid room id")
		return
	}

	if err := h.wsManager.ServeRoom(w, r, roomID); err != nil {
		h.logger.Warn("websocket rejected", "room_id", roomID, "error", err)
		ws.WriteWebSocketError(w, err)
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
