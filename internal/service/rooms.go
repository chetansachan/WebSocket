package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/google/uuid"

	"websocket-chat/internal/store"
)

const (
	maxUserNameLength  = 80
	maxGroupNameLength = 80
)

type RoomRepository interface {
	CreateDirectRoom(ctx context.Context) (store.Room, error)
	GetOrCreateGroupRoom(ctx context.Context, groupName string) (store.RoomSummary, error)
	CountParticipants(ctx context.Context, roomID uuid.UUID) (int, error)
	JoinRoom(ctx context.Context, roomID uuid.UUID, userName string) (store.RoomSummary, error)
}

type RoomService struct {
	repository RoomRepository
	baseURL    string
}

type DirectRoomResponse struct {
	RoomID           uuid.UUID `json:"room_id"`
	RoomType         string    `json:"room_type"`
	ParticipantCount int       `json:"participant_count"`
	MaxParticipants  int       `json:"max_participants"`
	WSURL            string    `json:"ws_url"`
	ChatURL          string    `json:"chat_url"`
}

type GroupRoomResponse struct {
	RoomID           uuid.UUID `json:"room_id"`
	RoomType         string    `json:"room_type"`
	GroupName        string    `json:"group_name"`
	ParticipantCount int       `json:"participant_count"`
	MaxParticipants  int       `json:"max_participants"`
	WSURL            string    `json:"ws_url"`
	ChatURL          string    `json:"chat_url"`
}

func NewRoomService(repository RoomRepository, baseURL string) *RoomService {
	return &RoomService{
		repository: repository,
		baseURL:    strings.TrimRight(baseURL, "/"),
	}
}

func (s *RoomService) CreateDirectRoom(ctx context.Context, userName string) (DirectRoomResponse, error) {
	userName, err := NormalizeUserName(userName)
	if err != nil {
		return DirectRoomResponse{}, err
	}

	room, err := s.repository.CreateDirectRoom(ctx)
	if err != nil {
		return DirectRoomResponse{}, err
	}

	summary, err := s.repository.JoinRoom(ctx, room.ID, userName)
	if err != nil {
		return DirectRoomResponse{}, err
	}

	return DirectRoomResponse{
		RoomID:           summary.Room.ID,
		RoomType:         string(summary.Room.Type),
		ParticipantCount: summary.ParticipantCount,
		MaxParticipants:  summary.Room.MaxParticipants,
		WSURL:            s.WebSocketURL(summary.Room.ID, userName),
		ChatURL:          s.ChatURL(summary.Room.ID, userName),
	}, nil
}

func (s *RoomService) JoinExistingRoom(ctx context.Context, roomID uuid.UUID, userName string) (DirectRoomResponse, error) {
	userName, err := NormalizeUserName(userName)
	if err != nil {
		return DirectRoomResponse{}, err
	}

	summary, err := s.repository.JoinRoom(ctx, roomID, userName)
	if err != nil {
		return DirectRoomResponse{}, err
	}

	return DirectRoomResponse{
		RoomID:           summary.Room.ID,
		RoomType:         string(summary.Room.Type),
		ParticipantCount: summary.ParticipantCount,
		MaxParticipants:  summary.Room.MaxParticipants,
		WSURL:            s.WebSocketURL(summary.Room.ID, userName),
		ChatURL:          s.ChatURL(summary.Room.ID, userName),
	}, nil
}

func (s *RoomService) JoinGroup(ctx context.Context, groupName string, userName string) (GroupRoomResponse, error) {
	groupName, err := NormalizeGroupName(groupName)
	if err != nil {
		return GroupRoomResponse{}, err
	}

	userName, err = NormalizeUserName(userName)
	if err != nil {
		return GroupRoomResponse{}, err
	}

	summary, err := s.repository.GetOrCreateGroupRoom(ctx, groupName)
	if err != nil {
		return GroupRoomResponse{}, err
	}

	summary, err = s.repository.JoinRoom(ctx, summary.Room.ID, userName)
	if err != nil {
		return GroupRoomResponse{}, err
	}

	return GroupRoomResponse{
		RoomID:           summary.Room.ID,
		RoomType:         string(summary.Room.Type),
		GroupName:        groupName,
		ParticipantCount: summary.ParticipantCount,
		MaxParticipants:  summary.Room.MaxParticipants,
		WSURL:            s.WebSocketURL(summary.Room.ID, userName),
		ChatURL:          s.ChatURL(summary.Room.ID, userName),
	}, nil
}

func (s *RoomService) WebSocketURL(roomID uuid.UUID, userName string) string {
	u, _ := url.Parse(s.baseURL)
	if u.Scheme == "https" {
		u.Scheme = "wss"
	} else {
		u.Scheme = "ws"
	}

	// Keep any path prefix the service is mounted behind (the hub serves this
	// app at /p/websocket-chat) instead of replacing it with a root-relative path.
	u.Path = basePathOf(u) + fmt.Sprintf("/ws/rooms/%s", roomID.String())
	q := u.Query()
	q.Set("user_name", userName)
	u.RawQuery = q.Encode()
	return u.String()
}

func (s *RoomService) ChatURL(roomID uuid.UUID, userName string) string {
	u, _ := url.Parse(s.baseURL)
	u.Path = basePathOf(u) + "/chat"
	q := u.Query()
	q.Set("room_id", roomID.String())
	q.Set("user_name", userName)
	u.RawQuery = q.Encode()
	return u.String()
}

// basePathOf returns the prefix the service is mounted under, so links keep
// working when it is served from a sub-path rather than the host root.
func basePathOf(u *url.URL) string {
	prefix := strings.TrimSuffix(u.Path, "/")
	if prefix == "" {
		return ""
	}
	return prefix
}

func NormalizeUserName(value string) (string, error) {
	name := strings.Join(strings.Fields(value), " ")
	if name == "" {
		return "", errors.New("user_name is required")
	}
	if len(name) > maxUserNameLength {
		return "", fmt.Errorf("user_name must be at most %d characters", maxUserNameLength)
	}
	return name, nil
}

func NormalizeGroupName(value string) (string, error) {
	name := strings.ToLower(strings.Join(strings.Fields(value), " "))
	if name == "" {
		return "", errors.New("group_name is required")
	}
	if len(name) > maxGroupNameLength {
		return "", fmt.Errorf("group_name must be at most %d characters", maxGroupNameLength)
	}
	return name, nil
}
