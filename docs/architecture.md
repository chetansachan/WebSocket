# Architecture

This project is a Go backend for a WebSocket chat application.

## Main Flow

1. A browser or API client asks for a room.
2. The HTTP route reserves the user in Postgres and returns a `room_id`, a `ws_url`, and a browser `chat_url`.
3. The client connects to `/ws/rooms/{roomID}?user_name=Alice`.
4. The backend checks Postgres again before accepting the WebSocket.
5. The WebSocket hub broadcasts messages to every active client in that room.
6. Every message is stored in Postgres before it is broadcast.

## Why Postgres Owns the Rules

Room limits must be durable. If the server restarts, the app must still know who joined a direct room or group. That is why `JoinRoom` locks the room row in Postgres and checks the participant count inside a transaction.

## Room Types

- Direct room: `type = direct`, `max_participants = 2`.
- Group room: `type = group`, `max_participants = 5`.

## Folder Structure

- `cmd/api`: starts the HTTP server.
- `internal/config`: reads environment variables.
- `internal/database`: creates the Postgres connection pool.
- `internal/store`: owns SQL queries and persistence models.
- `internal/service`: validates input and builds URLs.
- `internal/httpapi`: owns HTTP routes, JSON handlers, and simple browser pages.
- `internal/ws`: owns WebSocket clients, hubs, and live message fan-out.
- `migrations`: contains database schema.
- `docs`: explains how the app works.

## Important Production Ideas Used

- Dependency injection: `main.go` wires store, service, WebSocket manager, and router together.
- Context timeouts: database and server operations are bounded.
- Graceful shutdown: the server stops cleanly on Ctrl+C or SIGTERM.
- Database transactions: room capacity checks are atomic.
- Package boundaries: HTTP code does not write SQL directly.
- Message persistence before broadcast: users only see messages that were saved.
