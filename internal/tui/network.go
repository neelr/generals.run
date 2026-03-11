package tui

import (
	"encoding/json"
	"log"

	"generals.run/internal/protocol"
	"github.com/gorilla/websocket"

	tea "github.com/charmbracelet/bubbletea"
)

// ServerMsg wraps a decoded server message as a Bubble Tea Msg.
type ServerMsg struct {
	Type    string
	Payload json.RawMessage
}

// ConnectedMsg is sent when the websocket connects.
type ConnectedMsg struct{}

// DisconnectedMsg is sent when the websocket disconnects.
type DisconnectedMsg struct {
	Err error
}

// NetworkManager handles the websocket connection.
type NetworkManager struct {
	conn     *websocket.Conn
	incoming chan tea.Msg
	outgoing chan []byte
	done     chan struct{}
}

// NewNetworkManager connects to the server.
func NewNetworkManager(addr string) (*NetworkManager, error) {
	url := "ws://" + addr + "/ws"
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		return nil, err
	}

	nm := &NetworkManager{
		conn:     conn,
		incoming: make(chan tea.Msg, 64),
		outgoing: make(chan []byte, 64),
		done:     make(chan struct{}),
	}

	go nm.readPump()
	go nm.writePump()

	nm.incoming <- ConnectedMsg{}
	return nm, nil
}

func (nm *NetworkManager) readPump() {
	defer func() {
		close(nm.done)
	}()
	for {
		_, message, err := nm.conn.ReadMessage()
		if err != nil {
			nm.incoming <- DisconnectedMsg{Err: err}
			return
		}
		var env protocol.Envelope
		if err := json.Unmarshal(message, &env); err != nil {
			continue
		}
		nm.incoming <- ServerMsg{Type: env.Type, Payload: env.Payload}
	}
}

func (nm *NetworkManager) writePump() {
	for {
		select {
		case data, ok := <-nm.outgoing:
			if !ok {
				return
			}
			if err := nm.conn.WriteMessage(websocket.TextMessage, data); err != nil {
				log.Printf("write error: %v", err)
				return
			}
		case <-nm.done:
			return
		}
	}
}

// Send sends a typed message to the server.
func (nm *NetworkManager) Send(msgType string, payload interface{}) {
	data, err := protocol.Encode(msgType, payload)
	if err != nil {
		return
	}
	select {
	case nm.outgoing <- data:
	default:
	}
}

// Close closes the connection.
func (nm *NetworkManager) Close() {
	nm.conn.Close()
}

// WaitForMsg returns a Cmd that waits for the next server message.
func (nm *NetworkManager) WaitForMsg() tea.Cmd {
	return func() tea.Msg {
		msg, ok := <-nm.incoming
		if !ok {
			return DisconnectedMsg{}
		}
		return msg
	}
}
