package main

import (
	"encoding/json"
	"log"
)

// RoomRequest represents a request to join or leave a room
type RoomRequest struct {
	client *Client
	room   string
}

// ClientMessage represents a message sent by a client
type ClientMessage struct {
	client  *Client
	message *Message
}

// Hub maintains active clients and broadcasts messages to rooms
type Hub struct {
	// All connected clients
	clients map[*Client]bool

	// Room name to clients mapping
	rooms map[string]map[*Client]bool

	// Inbound messages to broadcast
	broadcast chan *ClientMessage

	// Register requests from clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Join room request
	joinRoom chan *RoomRequest

	// Leave room request
	leaveRoom chan *RoomRequest
}

func newHub() *Hub {
	return &Hub{
		broadcast:  make(chan *ClientMessage),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		joinRoom:   make(chan *RoomRequest),
		leaveRoom:  make(chan *RoomRequest),
		clients:    make(map[*Client]bool),
		rooms:      make(map[string]map[*Client]bool),
	}
}

func (h *Hub) run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
			log.Printf("Client connected: %s", client.Username)

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				// Remove from current room if in one
				if room := h.clientRoom(client); room != "" {
					h.removeFromRoom(client, room)
				}
				delete(h.clients, client)
				close(client.send)
				log.Printf("Client disconnected: %s", client.Username)
			}

		case req := <-h.joinRoom:
			h.handleJoinRoom(req.client, req.room)

		case req := <-h.leaveRoom:
			h.removeFromRoom(req.client, req.room)

		case req := <-h.broadcast:
			h.handleMessage(req.client, req.message)
		}
	}
}

func (h *Hub) handleMessage(client *Client, msg *Message) {
	room := h.clientRoom(client)
	if room == "" {
		return
	}

	msg.Room = room
	msg.Username = client.Username
	h.broadcastToRoom(msg)
}

func (h *Hub) clientRoom(client *Client) string {
	for room, clients := range h.rooms {
		if clients[client] {
			return room
		}
	}

	return ""
}

func (h *Hub) handleJoinRoom(client *Client, room string) {
	// Leave current room if in one
	if currentRoom := h.clientRoom(client); currentRoom != "" {
		h.removeFromRoom(client, currentRoom)
	}

	// Create room if it doesn't exist
	if h.rooms[room] == nil {
		h.rooms = make(map[string]map[*Client]bool)
		log.Printf("Room created: %s", room)
	}

	// Add client to room
	h.rooms[room][client] = true
	log.Printf("%s joined room: %s", client.Username, room)

	// Notify room members
	joinMsg := &Message{
		Type:     "join",
		Room:     room,
		Username: client.Username,
		Content:  client.Username + " joined the room",
	}
	h.broadcastToRoom(joinMsg)
}

func (h *Hub) removeFromRoom(client *Client, room string) {
	if clients, ok := h.rooms[room]; ok {
		if _, ok := clients[client]; ok {
			delete(clients, client)

			// Notify room about departure
			leaveMsg := &Message{
				Type:     "leave",
				Room:     room,
				Username: client.Username,
				Content:  client.Username + " left the room",
			}
			h.broadcastToRoom(leaveMsg)

			// Clean up empty rooms
			if len(clients) == 0 {
				delete(h.rooms, room)
				log.Printf("Room deleted: %s", room)
			}

			log.Printf("%s left the room: %s", client.Username, room)
		}
	}
}

func (h *Hub) broadcastToRoom(msg *Message) {
	clients, ok := h.rooms[msg.Room]
	if !ok {
		return
	}

	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("error marshalling message: %v", err)
		return
	}

	for client := range clients {
		select {
		case client.send <- data:
			// Message sent successfully
		default:
			// Client buffer full, disconnect them
			close(client.send)
			delete(clients, client)
			delete(h.clients, client)
		}
	}
}
