package server

import (
	"encoding/json"
	"log"
	"sync"

	"generals.run/internal/game"
	"generals.run/internal/protocol"
	"github.com/google/uuid"
)

// Hub is the central coordinator that manages clients, lobbies, and game rooms.
type Hub struct {
	mu         sync.Mutex
	clients    map[*Client]bool
	lobbies    map[string]*Lobby
	rooms      map[string]*Room
	register   chan *Client
	unregister chan *Client
}

// NewHub creates a new Hub.
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		lobbies:    make(map[string]*Lobby),
		rooms:      make(map[string]*Room),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

// Run starts the hub's main event loop.
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			n := len(h.clients)
			h.mu.Unlock()
			log.Printf("client connected (total: %d)", n)
		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				h.removeClient(client)
				delete(h.clients, client)
				close(client.send)
				log.Printf("client disconnected (total: %d)", len(h.clients))
			}
			h.mu.Unlock()
		}
	}
}

func (h *Hub) removeClient(c *Client) {
	if c.LobbyID != "" {
		lobbyID := c.LobbyID
		if lobby, ok := h.lobbies[lobbyID]; ok {
			if empty := lobby.RemoveClient(c); empty {
				delete(h.lobbies, lobbyID)
			}
		}
	}
	if c.RoomID != "" {
		if room, ok := h.rooms[c.RoomID]; ok {
			room.HandleDisconnect(c.PlayerIdx)
		}
	}
}

// handleMessage routes an incoming message from a client.
func (h *Hub) handleMessage(c *Client, env *protocol.Envelope) {
	h.mu.Lock()
	defer h.mu.Unlock()

	switch env.Type {
	case protocol.MsgSetName:
		var msg protocol.SetNameMsg
		if err := json.Unmarshal(env.Payload, &msg); err != nil {
			return
		}
		c.PlayerName = msg.Name
		log.Printf("player set name: %s", msg.Name)

	case protocol.MsgListLobbies:
		lobbies := make([]protocol.LobbyInfo, 0, len(h.lobbies))
		for _, l := range h.lobbies {
			lobbies = append(lobbies, l.Info())
		}
		c.SendMsg(protocol.MsgLobbyList, protocol.LobbyListMsg{Lobbies: lobbies})

	case protocol.MsgCreateLobby:
		var msg protocol.CreateLobbyMsg
		if err := json.Unmarshal(env.Payload, &msg); err != nil {
			return
		}
		if c.PlayerName == "" {
			c.SendMsg(protocol.MsgError, protocol.ErrorMsg{Message: "set your name first"})
			return
		}
		if c.LobbyID != "" {
			c.SendMsg(protocol.MsgError, protocol.ErrorMsg{Message: "already in a lobby"})
			return
		}
		id := uuid.New().String()[:8]
		lobby := NewLobby(id, msg.Name, c)
		if msg.TickMs > 0 {
			lobby.TickMs = msg.TickMs
		}
		c.LobbyID = id
		h.lobbies[id] = lobby
		lobby.BroadcastUpdate()
		log.Printf("lobby created: id=%s name=%s tick=%dms by=%s", id, msg.Name, lobby.TickMs, c.PlayerName)

	case protocol.MsgJoinLobby:
		var msg protocol.JoinLobbyMsg
		if err := json.Unmarshal(env.Payload, &msg); err != nil {
			return
		}
		if c.PlayerName == "" {
			c.SendMsg(protocol.MsgError, protocol.ErrorMsg{Message: "set your name first"})
			return
		}
		if c.LobbyID != "" {
			c.SendMsg(protocol.MsgError, protocol.ErrorMsg{Message: "already in a lobby"})
			return
		}
		lobby, ok := h.lobbies[msg.LobbyID]
		if !ok {
			c.SendMsg(protocol.MsgError, protocol.ErrorMsg{Message: "lobby not found"})
			return
		}
		if !lobby.AddClient(c) {
			c.SendMsg(protocol.MsgError, protocol.ErrorMsg{Message: "lobby is full"})
			return
		}
		log.Printf("player %s joined lobby %s", c.PlayerName, msg.LobbyID)

	case protocol.MsgLeaveLobby:
		if c.LobbyID == "" {
			return
		}
		lobbyID := c.LobbyID
		if lobby, ok := h.lobbies[lobbyID]; ok {
			if empty := lobby.RemoveClient(c); empty {
				delete(h.lobbies, lobbyID)
			}
		}

	case protocol.MsgStartGame:
		if c.LobbyID == "" {
			return
		}
		lobby, ok := h.lobbies[c.LobbyID]
		if !ok {
			return
		}
		if lobby.Host != c {
			c.SendMsg(protocol.MsgError, protocol.ErrorMsg{Message: "only host can start"})
			return
		}
		if len(lobby.Clients) < 2 {
			c.SendMsg(protocol.MsgError, protocol.ErrorMsg{Message: "need at least 2 players"})
			return
		}
		room := NewRoomFromLobby(lobby)
		room.OnDone = func() {
			// Use a goroutine to avoid deadlock: OnDone may be called from
			// Surrender which is called from removeClient while h.mu is held.
			go func() {
				h.mu.Lock()
				delete(h.rooms, room.ID)
				h.mu.Unlock()
				log.Printf("room %s removed", room.ID)
			}()
		}
		h.rooms[room.ID] = room
		delete(h.lobbies, lobby.ID)

	case protocol.MsgAttack:
		var msg protocol.AttackMsg
		if err := json.Unmarshal(env.Payload, &msg); err != nil {
			return
		}
		if c.RoomID == "" {
			return
		}
		room, ok := h.rooms[c.RoomID]
		if !ok {
			return
		}
		move := game.Move{
			From:      game.Position{Row: msg.FromRow, Col: msg.FromCol},
			Direction: game.Direction(msg.Direction),
			SplitArmy: msg.Split,
		}
		room.Engine.QueueMove(c.PlayerIdx, move)

	case protocol.MsgClearQueue:
		if c.RoomID == "" {
			return
		}
		if room, ok := h.rooms[c.RoomID]; ok {
			room.Engine.ClearQueue(c.PlayerIdx)
		}

	case protocol.MsgSurrender:
		if c.RoomID == "" {
			return
		}
		if room, ok := h.rooms[c.RoomID]; ok {
			room.Engine.Surrender(c.PlayerIdx)
		}
	}
}
