package server

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"generals.run/internal/protocol"
	"github.com/gorilla/websocket"
)

func TestE2EGameFlow(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	s := &Server{
		hub: hub,
		upgrader: websocket.Upgrader{},
	}

	ts := httptest.NewServer(nil)
	ts.Config.Handler = nil
	ts.Close()

	// Use httptest server
	mux := httptest.NewServer(nil)
	mux.Close()

	// Start a proper test server
	srv := httptest.NewServer(s.wsHandler())
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")

	dial := func() *websocket.Conn {
		c, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
		if err != nil {
			t.Fatalf("dial error: %v", err)
		}
		return c
	}

	send := func(c *websocket.Conn, msgType string, payload interface{}) {
		data, _ := protocol.Encode(msgType, payload)
		c.WriteMessage(websocket.TextMessage, data)
	}

	readMsg := func(c *websocket.Conn) (string, json.RawMessage) {
		c.SetReadDeadline(time.Now().Add(2 * time.Second))
		_, msg, err := c.ReadMessage()
		if err != nil {
			t.Fatalf("read error: %v", err)
		}
		var env protocol.Envelope
		json.Unmarshal(msg, &env)
		return env.Type, env.Payload
	}

	readUntil := func(c *websocket.Conn, target string) json.RawMessage {
		for i := 0; i < 20; i++ {
			typ, payload := readMsg(c)
			if typ == target {
				return payload
			}
		}
		t.Fatalf("did not receive %s", target)
		return nil
	}

	c1 := dial()
	defer c1.Close()
	c2 := dial()
	defer c2.Close()

	time.Sleep(50 * time.Millisecond)

	// Set names
	send(c1, protocol.MsgSetName, protocol.SetNameMsg{Name: "Alice"})
	send(c2, protocol.MsgSetName, protocol.SetNameMsg{Name: "Bob"})

	// Create lobby
	send(c1, protocol.MsgCreateLobby, protocol.CreateLobbyMsg{Name: "test"})
	time.Sleep(50 * time.Millisecond)

	// Read lobby update from c1
	payload := readUntil(c1, protocol.MsgLobbyUpdate)
	var lu protocol.LobbyUpdateMsg
	json.Unmarshal(payload, &lu)
	t.Logf("lobby update: %+v", lu)

	if len(lu.Players) != 1 || lu.Players[0] != "Alice" {
		t.Fatalf("unexpected lobby state: %+v", lu)
	}

	// c2 joins lobby
	send(c2, protocol.MsgJoinLobby, protocol.JoinLobbyMsg{LobbyID: lu.LobbyID})
	time.Sleep(50 * time.Millisecond)

	// Read updated lobby state
	payload = readUntil(c1, protocol.MsgLobbyUpdate)
	json.Unmarshal(payload, &lu)
	t.Logf("lobby after join: %+v", lu)

	if len(lu.Players) != 2 {
		t.Fatalf("expected 2 players, got %d", len(lu.Players))
	}

	// Start game
	send(c1, protocol.MsgStartGame, protocol.StartGameMsg{})
	time.Sleep(100 * time.Millisecond)

	// Both clients should receive game_start
	payload = readUntil(c1, protocol.MsgGameStart)
	var gs1 protocol.GameStartMsg
	json.Unmarshal(payload, &gs1)
	t.Logf("c1 game_start: idx=%d map=%dx%d", gs1.PlayerIndex, gs1.MapWidth, gs1.MapHeight)

	payload = readUntil(c2, protocol.MsgGameStart)
	var gs2 protocol.GameStartMsg
	json.Unmarshal(payload, &gs2)
	t.Logf("c2 game_start: idx=%d map=%dx%d", gs2.PlayerIndex, gs2.MapWidth, gs2.MapHeight)

	if gs1.PlayerIndex == gs2.PlayerIndex {
		t.Fatal("both players have the same index")
	}

	// Wait for game updates
	time.Sleep(600 * time.Millisecond)

	payload = readUntil(c1, protocol.MsgGameUpdate)
	var gu protocol.GameUpdateMsg
	json.Unmarshal(payload, &gu)
	t.Logf("c1 game_update: turn=%d board=%dx%d", gu.Turn, len(gu.Board), len(gu.Board[0]))

	if gu.Turn < 1 {
		t.Fatal("expected at least turn 1")
	}
	if len(gu.Board) != gs1.MapHeight {
		t.Fatalf("board height mismatch: %d vs %d", len(gu.Board), gs1.MapHeight)
	}

	fmt.Println("E2E test passed!")
}
