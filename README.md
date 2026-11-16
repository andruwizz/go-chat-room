# Go Chat Room

A simple real-time, room-based chat application written in Go using [Gorilla WebSocket](https://github.com/gorilla/websocket), with a lightweight browser frontend.

## Features

*   **Real-time messaging** over WebSocket (`/ws`).
*   **Chat rooms**: join a room (created on demand) and chat with its members.
*   **Join / leave notifications** broadcast to everyone in the room.
*   **Automatic room cleanup**: empty rooms are deleted.
*   **Single-room membership**: joining a new room leaves the current one.
*   **Slow-client protection**: clients whose send buffer is full are disconnected.
*   **Static frontend** served directly by the Go server.

## Tech Stack

*   **Language**: [Go](https://go.dev/) (1.25+)
*   **WebSocket**: [gorilla/websocket](https://github.com/gorilla/websocket) v1.5.3
*   **Frontend**: Plain HTML/JS (`static/index.html`)

## Architecture Overview

```
  Browser ──WebSocket──> serveWs ──> Client (readPump / writePump)
                                        │
                                        ▼
                                  +-----------+
                                  |    Hub    |  single goroutine event loop
                                  | clients   |  register / unregister
                                  | rooms     |  joinRoom / leaveRoom
                                  | broadcast |  message fan-out per room
                                  +-----------+
```

Each connection has a read pump and a write pump goroutine. All shared state (clients and rooms) is owned by the hub's `run` loop, so it is updated through channels without locks.

## Project Structure

```
├── main.go        # HTTP server, WebSocket upgrade, static file serving
├── client.go      # Client connection with read/write pumps
├── hub.go         # Hub: client registry, rooms, broadcasting
├── message.go     # Message type
├── static/
│   └── index.html # Chat frontend
├── go.mod
└── go.sum
```

## Prerequisites

- [Go](https://go.dev/dl/) 1.22+ (tested with Go 1.26)

## Getting Started

### Run

```bash
git clone <repo-url>
cd go-chat-room
go run .
```

Open <http://localhost:8080> in one or more browser tabs and start chatting.

### Build

```bash
go build -o go-chat-room .
./go-chat-room
```

> The server serves `./static` relative to the working directory, so run it from the project root.

## WebSocket Protocol

Connect to:

```
ws://localhost:8080/ws?username=<name>
```

If `username` is omitted, it defaults to `anonymous`.

Messages are JSON:

```json
{
  "type": "message",
  "room": "general",
  "username": "alice",
  "content": "Hello!"
}
```

| `type`    | Direction       | Description                                              |
| --------- | --------------- | -------------------------------------------------------- |
| `join`    | client → server | Join the room given in `room` (leaves the current one).  |
| `leave`   | client → server | Leave the room given in `room`.                          |
| `message` | both            | Send a message to the sender's current room.             |

The server also broadcasts `join` and `leave` messages to room members when someone enters or leaves. The `room` and `username` of chat messages are set by the server.

## Notes

*   `CheckOrigin` allows all origins for development; restrict it in production.
*   Messages are not persisted; rooms live in memory only.

## Reference

This repository is a hands-on from this post  [OneUptime - How to Build a WebSocket Chat App with Rooms in Go](https://oneuptime.com/blog/post/2026-01-25-websocket-chat-app-rooms-go/view)