package store

import (
	"time"

	"github.com/google/uuid"
)

type RoomType string

const (
	RoomTypeDirect RoomType = "direct"
	RoomTypeGroup  RoomType = "group"
)

type Room struct {
	ID              uuid.UUID `json:"id"`
	Type            RoomType  `json:"type"`
	Name            *string   `json:"name,omitempty"`
	MaxParticipants int       `json:"max_participants"`
	CreatedAt       time.Time `json:"created_at"`
}

type Message struct {
	ID         int64     `json:"id"`
	RoomID     uuid.UUID `json:"room_id"`
	SenderName string    `json:"sender_name"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
}

type RoomSummary struct {
	Room             Room `json:"room"`
	ParticipantCount int  `json:"participant_count"`
}
