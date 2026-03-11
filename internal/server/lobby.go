package server

import "generals.run/internal/protocol"

// Lobby is a pre-game waiting room.
type Lobby struct {
	ID      string
	Name    string
	Host    *Client
	Clients []*Client
	TickMs  int // Tick duration in ms (default 500)
}

// NewLobby creates a new lobby.
func NewLobby(id, name string, host *Client) *Lobby {
	return &Lobby{
		ID:      id,
		Name:    name,
		Host:    host,
		Clients: []*Client{host},
		TickMs:  500,
	}
}

// AddClient adds a player to the lobby.
func (l *Lobby) AddClient(c *Client) bool {
	l.Clients = append(l.Clients, c)
	c.LobbyID = l.ID
	l.BroadcastUpdate()
	return true
}

// RemoveClient removes a player from the lobby. Returns true if lobby is now empty.
func (l *Lobby) RemoveClient(c *Client) bool {
	c.LobbyID = ""
	for i, cl := range l.Clients {
		if cl == c {
			l.Clients = append(l.Clients[:i], l.Clients[i+1:]...)
			break
		}
	}
	if len(l.Clients) == 0 {
		return true
	}
	// Transfer host if needed.
	if l.Host == c {
		l.Host = l.Clients[0]
	}
	l.BroadcastUpdate()
	return false
}

// BroadcastUpdate sends the current lobby state to all clients.
func (l *Lobby) BroadcastUpdate() {
	names := make([]string, len(l.Clients))
	hostIdx := 0
	for i, c := range l.Clients {
		names[i] = c.PlayerName
		if c == l.Host {
			hostIdx = i
		}
	}
	msg := protocol.LobbyUpdateMsg{
		LobbyID:   l.ID,
		Players:   names,
		HostIndex: hostIdx,
	}
	for _, c := range l.Clients {
		c.SendMsg(protocol.MsgLobbyUpdate, msg)
	}
}

// Info returns a LobbyInfo for the lobby list.
func (l *Lobby) Info() protocol.LobbyInfo {
	return protocol.LobbyInfo{
		ID:          l.ID,
		Name:        l.Name,
		PlayerCount: len(l.Clients),
		HostName:    l.Host.PlayerName,
		TickMs:      l.TickMs,
	}
}
