package store

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStore struct {
	db *pgxpool.Pool
}

func NewPostgresStore(db *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) CreateDirectRoom(ctx context.Context) (Room, error) {
	const query = `
		INSERT INTO rooms (type, max_participants)
		VALUES ($1, $2)
		RETURNING id, type, name, max_participants, created_at`

	return scanRoom(s.db.QueryRow(ctx, query, RoomTypeDirect, 2))
}

func (s *PostgresStore) GetOrCreateGroupRoom(ctx context.Context, groupName string) (RoomSummary, error) {
	normalizedName := normalizeGroupName(groupName)
	const upsert = `
		INSERT INTO rooms (type, name, max_participants)
		VALUES ($1, $2, $3)
		ON CONFLICT (name)
		DO UPDATE SET name = EXCLUDED.name
		RETURNING id, type, name, max_participants, created_at`

	room, err := scanRoom(s.db.QueryRow(ctx, upsert, RoomTypeGroup, normalizedName, 5))
	if err != nil {
		return RoomSummary{}, err
	}

	count, err := s.CountParticipants(ctx, room.ID)
	if err != nil {
		return RoomSummary{}, err
	}

	return RoomSummary{Room: room, ParticipantCount: count}, nil
}

func (s *PostgresStore) GetRoom(ctx context.Context, roomID uuid.UUID) (Room, error) {
	const query = `
		SELECT id, type, name, max_participants, created_at
		FROM rooms
		WHERE id = $1`

	room, err := scanRoom(s.db.QueryRow(ctx, query, roomID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Room{}, ErrRoomNotFound
	}
	return room, err
}

func (s *PostgresStore) CountParticipants(ctx context.Context, roomID uuid.UUID) (int, error) {
	const query = `SELECT COUNT(*) FROM participants WHERE room_id = $1`

	var count int
	if err := s.db.QueryRow(ctx, query, roomID).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (s *PostgresStore) JoinRoom(ctx context.Context, roomID uuid.UUID, userName string) (RoomSummary, error) {
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return RoomSummary{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	const roomQuery = `
		SELECT id, type, name, max_participants, created_at
		FROM rooms
		WHERE id = $1
		FOR UPDATE`

	room, err := scanRoom(tx.QueryRow(ctx, roomQuery, roomID))
	if errors.Is(err, pgx.ErrNoRows) {
		return RoomSummary{}, ErrRoomNotFound
	}
	if err != nil {
		return RoomSummary{}, err
	}

	const existsQuery = `
		SELECT EXISTS (
			SELECT 1
			FROM participants
			WHERE room_id = $1 AND user_name = $2
		)`

	var alreadyJoined bool
	if err := tx.QueryRow(ctx, existsQuery, roomID, userName).Scan(&alreadyJoined); err != nil {
		return RoomSummary{}, err
	}

	const countQuery = `SELECT COUNT(*) FROM participants WHERE room_id = $1`
	var count int
	if err := tx.QueryRow(ctx, countQuery, roomID).Scan(&count); err != nil {
		return RoomSummary{}, err
	}

	if !alreadyJoined && count >= room.MaxParticipants {
		return RoomSummary{}, ErrRoomFull
	}

	const insert = `
		INSERT INTO participants (room_id, user_name)
		VALUES ($1, $2)
		ON CONFLICT (room_id, user_name)
		DO UPDATE SET last_seen_at = NOW()`

	if _, err := tx.Exec(ctx, insert, roomID, userName); err != nil {
		return RoomSummary{}, err
	}

	if !alreadyJoined {
		count++
	}

	if err := tx.Commit(ctx); err != nil {
		return RoomSummary{}, err
	}

	return RoomSummary{Room: room, ParticipantCount: count}, nil
}

func (s *PostgresStore) SaveMessage(ctx context.Context, roomID uuid.UUID, senderName string, body string) (Message, error) {
	const query = `
		INSERT INTO messages (room_id, sender_name, body)
		VALUES ($1, $2, $3)
		RETURNING id, room_id, sender_name, body, created_at`

	var message Message
	err := s.db.QueryRow(ctx, query, roomID, senderName, body).Scan(
		&message.ID,
		&message.RoomID,
		&message.SenderName,
		&message.Body,
		&message.CreatedAt,
	)
	return message, err
}

func (s *PostgresStore) ListRecentMessages(ctx context.Context, roomID uuid.UUID, limit int) ([]Message, error) {
	const query = `
		SELECT id, room_id, sender_name, body, created_at
		FROM (
			SELECT id, room_id, sender_name, body, created_at
			FROM messages
			WHERE room_id = $1
			ORDER BY created_at DESC
			LIMIT $2
		) recent
		ORDER BY created_at ASC`

	rows, err := s.db.Query(ctx, query, roomID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	messages := make([]Message, 0, limit)
	for rows.Next() {
		var message Message
		if err := rows.Scan(&message.ID, &message.RoomID, &message.SenderName, &message.Body, &message.CreatedAt); err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}

	return messages, rows.Err()
}

func scanRoom(row pgx.Row) (Room, error) {
	var room Room
	err := row.Scan(
		&room.ID,
		&room.Type,
		&room.Name,
		&room.MaxParticipants,
		&room.CreatedAt,
	)
	return room, err
}

func normalizeGroupName(name string) string {
	return strings.ToLower(strings.Join(strings.Fields(name), " "))
}
