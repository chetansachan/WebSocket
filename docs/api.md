# API

## Health

```http
GET /healthz
```

Response:

```json
{"status":"ok"}
```

## Create Direct Room

```http
POST /api/v1/rooms/direct
Content-Type: application/json
```

Body:

```json
{"user_name":"Alice"}
```

Response:

```json
{
  "room_id": "uuid",
  "room_type": "direct",
  "participant_count": 1,
  "max_participants": 2,
  "ws_url": "ws://localhost:8080/ws/rooms/uuid?user_name=Alice",
  "chat_url": "http://localhost:8080/chat?room_id=uuid&user_name=Alice"
}
```

Give the `room_id` or `chat_url` to the second user. A third unique user will be rejected.

## Join Existing Room

Use this for the second direct-chat user, or for any existing room.

```http
POST /api/v1/rooms/{roomID}/join
Content-Type: application/json
```

Body:

```json
{"user_name":"Bob"}
```

Response:

```json
{
  "room_id": "uuid",
  "room_type": "direct",
  "participant_count": 2,
  "max_participants": 2,
  "ws_url": "ws://localhost:8080/ws/rooms/uuid?user_name=Bob",
  "chat_url": "http://localhost:8080/chat?room_id=uuid&user_name=Bob"
}
```

## Join Group Room

```http
POST /api/v1/groups/join
Content-Type: application/json
```

Body:

```json
{"group_name":"project alpha","user_name":"Alice"}
```

Response:

```json
{
  "room_id": "uuid",
  "room_type": "group",
  "group_name": "project alpha",
  "participant_count": 1,
  "max_participants": 5,
  "ws_url": "ws://localhost:8080/ws/rooms/uuid?user_name=Alice",
  "chat_url": "http://localhost:8080/chat?room_id=uuid&user_name=Alice"
}
```

The route creates the group if it does not exist. If the group already exists, the same group name returns the same room. It also reserves the user's seat in Postgres.

## Connect WebSocket

```http
GET /ws/rooms/{roomID}?user_name=Alice
```

Send this JSON over the socket:

```json
{"type":"message","body":"Hello everyone"}
```

Receive events:

```json
{"type":"history","messages":[]}
```

```json
{"type":"user_joined","sender":"Alice"}
```

```json
{"type":"message","message":{"sender_name":"Alice","body":"Hello everyone"}}
```

```json
{"type":"user_left","sender":"Alice"}
```

## Browser Routes

- `/direct`: create a direct room.
- `/group`: enter a group name and user name.
- `/chat?room_id=...&user_name=...`: connect to the WebSocket and chat.
