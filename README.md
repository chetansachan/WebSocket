# WebSocket Chat Backend

A production-style Go backend for direct and group chat over WebSockets.

## Features

- Direct rooms with a maximum of 2 unique users.
- Group rooms with a maximum of 5 unique users.
- Browser pages for `/direct`, `/group`, and `/chat`.
- JSON APIs that return `room_id` and `ws_url`.
- Join route for the second user in a direct room.
- Postgres persistence for rooms, participants, and messages.
- One WebSocket route: `/ws/rooms/{roomID}?user_name=Alice`.

## Quick Start

1. Start Postgres:

```bash
docker compose up -d
```

2. Copy the example environment:

```bash
cp .env.example .env
```

3. Run the migration:

```bash
set DATABASE_URL=postgres://postgres:postgres@localhost:5432/websocket_chat?sslmode=disable
make migrate-up
```

On PowerShell:

```powershell
$env:DATABASE_URL="postgres://postgres:postgres@localhost:5432/websocket_chat?sslmode=disable"
make migrate-up
```

4. Run the API:

```bash
make run
```

5. Open:

- `http://localhost:8080/direct`
- `http://localhost:8080/group`

For direct chat, the first user creates the room and shares the `room_id`. The second user pastes that room ID on `/direct` to join.

## Docs

- [Architecture](docs/architecture.md)
- [API](docs/api.md)
- [Beginner Code Walkthrough](docs/code-walkthrough.md)
