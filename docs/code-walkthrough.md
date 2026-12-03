# Beginner Code Walkthrough

This guide explains each file in small pieces. Some lines are grouped together when they form one idea, like imports or struct fields.

## `go.mod`

| Line | Explanation |
| --- | --- |
| `module websocket-chat` | Names this Go module. Local imports start with `websocket-chat/...`. |
| `go 1.23` | Tells Go which language version the module targets. |
| `require (...)` | Lists third-party packages. |
| `chi` | HTTP router. It keeps route definitions clean. |
| `google/uuid` | Parses and prints UUID room IDs. |
| `gorilla/websocket` | Handles WebSocket upgrade, reads, writes, ping, and pong. |
| `pgx` | Fast Postgres driver and connection pool. |
| `godotenv` | Lets local development read `.env` automatically. |

## `go.sum`

| Line | Explanation |
| --- | --- |
| checksum rows | Go generates this file to lock the exact dependency versions downloaded by `go mod tidy`. You normally do not edit it by hand. |

## `.gitignore`

| Line | Explanation |
| --- | --- |
| `.env` | Keeps local secrets and machine-specific settings out of source control. |
| `*.exe` | Ignores Windows build outputs such as `api.exe`. |
| `bin/`, `tmp/`, `coverage.out` | Ignores common generated development artifacts. |

## `.env.example`

| Line | Explanation |
| --- | --- |
| `APP_ADDR=:8080` | Server listens on port 8080. |
| `APP_BASE_URL=http://localhost:8080` | Used to build browser and WebSocket URLs in API responses. |
| `DATABASE_URL=...` | Connection string for Postgres. |

## `Makefile`

| Line | Explanation |
| --- | --- |
| `.PHONY: ...` | Tells Make these names are commands, not files to create. |
| `run` | Starts the Go API with `go run ./cmd/api`. |
| `test` | Runs all Go tests. |
| `tidy` | Cleans and verifies Go module dependencies. |
| `migrate-up` | Runs the SQL migration through `psql` using `DATABASE_URL`. |

## `README.md`

| Section | Explanation |
| --- | --- |
| Title | Names the project. |
| Features | Lists the main behavior: direct chat, group chat, JSON APIs, WebSocket route, and Postgres persistence. |
| Quick Start | Shows how to start Postgres, run the migration, and run the API. |
| Docs | Links to the deeper explanations in the `docs` folder. |

## `docker-compose.yml`

| Section | Explanation |
| --- | --- |
| `services.postgres` | Starts one Postgres container for local development. |
| `image: postgres:16-alpine` | Uses a small official Postgres image. |
| `environment` | Sets the database name, user, and password. |
| `ports` | Exposes Postgres on local port `5432`. |
| `volumes` | Keeps database data when the container restarts. |
| `healthcheck` | Lets Docker know when Postgres is ready. |

## `migrations/001_init.sql`

| Line or Block | Explanation |
| --- | --- |
| `CREATE EXTENSION IF NOT EXISTS pgcrypto;` | Enables `gen_random_uuid()` so Postgres can create room IDs. |
| `DO $$ ... CREATE TYPE room_type ...` | Creates an enum for `direct` and `group`. The guard avoids failure if the migration runs again. |
| `CREATE TABLE rooms` | Stores one row per chat room. |
| `id UUID PRIMARY KEY` | The public room ID. UUIDs are hard to guess. |
| `type room_type NOT NULL` | Distinguishes direct and group rooms. |
| `name TEXT UNIQUE` | Group name is unique. Direct rooms use `NULL`, and Postgres allows many `NULL` values in a unique column. |
| `max_participants` | Stores `2` for direct rooms and `5` for groups. |
| `CREATE TABLE participants` | Stores unique users who have joined each room. |
| `UNIQUE (room_id, user_name)` | Prevents the same user from consuming multiple seats in the same room. |
| `CREATE TABLE messages` | Stores chat messages. |
| `CHECK (char_length(body) <= 2000)` | Adds a database-level message length limit. |
| `idx_participants_room_id` | Speeds up participant counting. |
| `idx_messages_room_created_at` | Speeds up loading recent room history. |

## `cmd/api/main.go`

| Line or Block | Explanation |
| --- | --- |
| `package main` | This file builds the executable program. |
| imports | Bring in standard library tools plus internal app packages. |
| `_ = godotenv.Load()` | Loads `.env` in development. It is ignored if the file does not exist. |
| `slog.New(...)` | Creates structured JSON logs, which are easier to search in production. |
| `config.Load()` | Reads environment variables and validates required values. |
| `signal.NotifyContext(...)` | Creates a context that ends when the process receives Ctrl+C or SIGTERM. |
| `database.Connect(...)` | Creates and verifies a Postgres connection pool. |
| `store.NewPostgresStore(db)` | Creates the persistence layer. |
| `service.NewRoomService(...)` | Creates the business layer for validation and URL building. |
| `ws.NewManager(...)` | Creates the WebSocket hub manager. |
| `httpapi.NewRouter(...)` | Builds all HTTP routes. |
| `http.Server{...}` | Configures server timeouts. Timeouts stop slow clients from holding resources forever. |
| `go func() { ListenAndServe }` | Starts HTTP serving in the background. |
| `<-ctx.Done()` | Waits until shutdown is requested. |
| `server.Shutdown(...)` | Gracefully stops accepting new requests and lets active requests finish. |

## `internal/config/config.go`

| Line or Block | Explanation |
| --- | --- |
| `type Config` | Holds app settings in one struct. |
| `Load()` | Reads all settings once at startup. |
| `getEnv("APP_ADDR", ":8080")` | Uses a default when the variable is missing. |
| `strings.TrimRight(..., "/")` | Avoids double slashes when building URLs later. |
| `DATABASE_URL is required` | Database config is mandatory, so startup fails fast if it is missing. |
| `url.ParseRequestURI` | Checks that `APP_BASE_URL` is a valid URL. |
| `getEnv` | Small helper that trims whitespace and applies a fallback. |

## `internal/database/postgres.go`

| Line or Block | Explanation |
| --- | --- |
| `pgxpool.ParseConfig` | Parses the Postgres connection string. |
| `MaxConns = 10` | Keeps the pool bounded. This is a conservative default for a small service. |
| `MinConns = 1` | Keeps one connection warm. |
| lifetime and idle settings | Recycle old or unused connections. |
| `pgxpool.NewWithConfig` | Creates the pool. |
| `context.WithTimeout(..., 5*time.Second)` | Gives the startup ping a deadline. |
| `pool.Ping` | Confirms the database is reachable before serving traffic. |

## `internal/store/errors.go`

| Line | Explanation |
| --- | --- |
| `ErrRoomNotFound` | Shared error for missing rooms. HTTP maps this to `404`. |
| `ErrRoomFull` | Shared error for direct or group capacity failures. HTTP maps this to `409`. |

## `internal/store/models.go`

| Line or Block | Explanation |
| --- | --- |
| `RoomType` | String type for room kinds. |
| `RoomTypeDirect`, `RoomTypeGroup` | Constants avoid typo bugs. |
| `Room` | Go version of the `rooms` table. |
| `Message` | Go version of the `messages` table. |
| `RoomSummary` | Combines a room with its participant count. This keeps route responses simple. |

## `internal/store/postgres.go`

| Line or Block | Explanation |
| --- | --- |
| `PostgresStore` | Concrete repository backed by Postgres. |
| `NewPostgresStore` | Constructor used by `main.go`. |
| `CreateDirectRoom` | Inserts a direct room with `max_participants = 2`. |
| `scanRoom` | Reuses room scanning code so every query maps columns the same way. |
| `GetOrCreateGroupRoom` | Creates a group if missing, or returns the existing group for the same normalized name. |
| `ON CONFLICT (name)` | Makes repeated group joins idempotent. We choose this so "project alpha" always maps to one room. |
| `CountParticipants` | Reads how many unique users already joined. |
| `GetRoom` | Finds a room by UUID and converts `pgx.ErrNoRows` into `ErrRoomNotFound`. |
| `JoinRoom` | The most important safety method. It checks and inserts membership in one transaction. |
| `FOR UPDATE` | Locks the room row so two users cannot both pass the capacity check at the same time. |
| `alreadyJoined` | Lets an existing participant reconnect without consuming another seat. |
| `if !alreadyJoined && count >= room.MaxParticipants` | Rejects only new users when the room is full. |
| `ON CONFLICT (room_id, user_name)` | Updates `last_seen_at` when a known user reconnects. |
| `tx.Commit` | Saves the participant change. The deferred rollback does nothing after a successful commit. |
| `SaveMessage` | Inserts a message and returns the saved row. We broadcast saved rows so clients get the database timestamp and ID. |
| `ListRecentMessages` | Loads the newest messages, then returns them oldest-to-newest for display. |
| `normalizeGroupName` | Keeps group names consistent inside the store too. |

## `internal/service/rooms.go`

| Line or Block | Explanation |
| --- | --- |
| `RoomRepository interface` | The service depends on behavior, not a concrete database type. This makes tests easier. |
| `RoomService` | Owns room use cases that are not raw SQL or HTTP. |
| response structs | Shape the JSON returned to clients. |
| `CreateDirectRoom` | Validates the username, creates a room, reserves the first seat, then builds URLs. |
| `JoinExistingRoom` | Validates the username, reserves a seat in an existing room, then builds URLs. This is how the second direct-chat user joins. |
| `JoinGroup` | Validates group and user names, gets or creates the group, reserves a seat, then builds URLs. |
| Membership in service | The HTTP route reserves a seat immediately. The WebSocket route checks again so a forged URL cannot bypass limits. |
| `WebSocketURL` | Converts `http` to `ws` and `https` to `wss`. |
| `ChatURL` | Builds a browser URL with query parameters. |
| `NormalizeUserName` | Trims and collapses whitespace. This avoids separate users named `"Alice"` and `" Alice "`. |
| `NormalizeGroupName` | Lowercases group names so `"Team"` and `"team"` become the same group. |

## `internal/httpapi/router.go`

| Line or Block | Explanation |
| --- | --- |
| `RouterConfig` | Lists dependencies needed by HTTP handlers. |
| `NewRouter` | Creates all routes in one place. |
| `middleware.RequestID` | Gives each request an ID for tracing logs. |
| `middleware.RealIP` | Reads the real client IP when behind a proxy. |
| `middleware.Recoverer` | Converts panics into HTTP 500 instead of crashing the server. |
| `middleware.Timeout` | Prevents a request from running forever. |
| page routes | Serve simple browser screens. |
| API routes | Serve JSON clients. |
| `/api/v1/rooms/{roomID}/join` | Lets a second direct-chat user join an existing room and receive a WebSocket URL. |
| WebSocket route | Upgrades HTTP to WebSocket for a room. |

## `internal/httpapi/handlers.go`

| Line or Block | Explanation |
| --- | --- |
| `Handler` | Holds dependencies shared by routes. |
| request structs | Define expected JSON bodies. |
| `Health` | Returns a small status response for monitoring. |
| `CreateDirectRoom` | Decodes JSON, calls the service, writes `201 Created`. |
| `JoinRoom` | Parses an existing room ID, reserves the user, and returns chat URLs. |
| `JoinGroup` | Decodes JSON, calls the service, maps full groups to `409 Conflict`. |
| `ConnectWebSocket` | Parses the room UUID and delegates WebSocket behavior to `ws.Manager`. |
| `writeJSON` | Central helper for JSON responses. |
| `writeError` | Central helper for error responses. |

## `internal/httpapi/pages.go`

| Line or Block | Explanation |
| --- | --- |
| page handler methods | Return HTML for the browser flows. |
| `writeHTML` | Sends HTML with the right content type. |
| `pageCSS` | Small shared stylesheet for all pages. |
| `homeHTML` | Links to direct and group flows. |
| `directHTML` | Lets a user create a two-person room and redirects to chat. |
| Direct join form | Lets the second user paste a room ID and join the direct room. |
| `groupHTML` | Lets a user enter a group name and redirects to chat. |
| `chatHTML` | Opens the WebSocket and renders messages. |
| Browser `fetch` calls | Use JSON APIs just like a real frontend would. |
| Browser `WebSocket` | Connects to `/ws/rooms/{roomID}` and sends message JSON. |
| `textContent` usage | Avoids injecting unsafe text as HTML for user data. |

## `internal/ws/hub.go`

| Line or Block | Explanation |
| --- | --- |
| `Store interface` | WebSocket code only knows the database actions it needs. |
| `Manager` | Keeps one live hub per room. |
| `sync.Mutex` | Protects the `hubs` map from concurrent access. |
| `Hub(roomID)` | Reuses an existing hub or starts a new one. |
| `Hub` | Owns live clients and message channels for one room. |
| `register` | Channel for new clients. |
| `unregister` | Channel for disconnected clients. |
| `inbound` | Channel for messages from clients. |
| `outboundEvent` | JSON shape sent to browsers. |
| `Run` | The hub event loop. One goroutine owns the `clients` map. |
| `sendHistory` | Sends recent messages to a client right after join. |
| `persistAndBroadcast` | Saves the message first, then broadcasts it. We choose this so clients never see unsaved messages. |
| `broadcast` | Sends an event to every connected client in the same room. |

## `internal/ws/client.go`

| Line or Block | Explanation |
| --- | --- |
| timeout constants | Control WebSocket read, write, ping, and message size behavior. |
| `upgrader` | Converts an HTTP request into a WebSocket connection. |
| `CheckOrigin` | Allows non-browser clients with no `Origin`, and only allows browser sockets from the same host. This is safer than accepting every website. |
| `Client` | Represents one browser or WebSocket connection. |
| `ServeRoom` | Validates username, joins the room in Postgres, upgrades the connection, and starts read/write pumps. |
| `JoinRoom` before upgrade | Rejects full or missing rooms before accepting the socket. |
| `readPump` | Reads JSON messages from the client. |
| `SetReadLimit` | Protects the server from very large messages. |
| `SetPongHandler` | Keeps the connection alive when the client responds to pings. |
| Message validation | Requires `{ "type": "message", "body": "..." }`. |
| `writePump` | Writes events to the client and sends periodic pings. |
| buffered `send` channel | Lets the hub queue a small number of outbound events without blocking immediately. |
| `sendEvent` | Drops a slow client when its buffer is full. This protects the room from one stuck connection. |
| `WriteWebSocketError` | Converts WebSocket setup errors into JSON HTTP errors. |

## `internal/service/rooms_test.go`

| Line or Block | Explanation |
| --- | --- |
| `TestNormalizeUserName` | Verifies user names trim and collapse whitespace. |
| `TestNormalizeGroupName` | Verifies group names trim, collapse whitespace, and lowercase. |
| `TestNormalizeUserNameRequiresValue` | Verifies blank names are rejected. |

## Why This Logic Was Chosen

- The direct room limit is checked in Postgres because memory resets on deploys and restarts.
- Group lookup uses the group name because the user asked for a URL where someone enters a group name and receives room data.
- WebSocket hubs are in memory because live socket connections are process-local. For multiple backend replicas, the next step would be Redis pub/sub or Postgres `LISTEN/NOTIFY`.
- The service builds URLs instead of handlers doing it so JSON APIs and browser pages share the same logic.
- Messages are saved before broadcasting because durable chat history is usually more important than pretending a failed write succeeded.
