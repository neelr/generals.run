package server

import (
	"log"
	"math/rand"
	"time"

	"generals.run/internal/game"
	"generals.run/internal/protocol"
)

// Room bridges a game engine to connected websocket clients.
type Room struct {
	ID      string
	Engine  *game.Engine
	Clients map[int]*Client // player index -> client
	OnDone  func()          // called when room should be removed
	done    bool
}

// NewRoomFromLobby creates a Room from a Lobby, initializing the game engine.
func NewRoomFromLobby(lobby *Lobby) *Room {
	numPlayers := len(lobby.Clients)
	cfg := game.DefaultConfig(numPlayers)
	tickMs := lobby.TickMs
	if tickMs < 50 {
		tickMs = 50
	}
	if tickMs > 2000 {
		tickMs = 2000
	}
	cfg.TickDuration = time.Duration(tickMs) * time.Millisecond

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	board, generals := game.GenerateMap(cfg, rng)

	engine := game.NewEngine(cfg, board, generals)

	clients := make(map[int]*Client)
	playerNames := make([]string, numPlayers)
	for i, c := range lobby.Clients {
		engine.Players[i].Name = c.PlayerName
		engine.Players[i].ID = c.PlayerName
		c.PlayerIdx = i
		c.RoomID = lobby.ID
		c.LobbyID = ""
		clients[i] = c
		playerNames[i] = c.PlayerName
	}

	room := &Room{
		ID:      lobby.ID,
		Engine:  engine,
		Clients: clients,
	}

	// Wire up callbacks.
	engine.OnTick = func(turn int, views map[int]*game.PlayerView) {
		room.broadcastUpdate(views)
	}
	engine.OnElim = func(eliminated, by int) {
		msg := protocol.PlayerEliminatedMsg{
			Eliminated: eliminated,
			By:         by,
			Name:       engine.Players[eliminated].Name,
			ByName:     engine.Players[by].Name,
		}
		for _, c := range room.Clients {
			c.SendMsg(protocol.MsgPlayerEliminated, msg)
		}
	}
	engine.OnEnd = func(winner int) {
		winnerName := ""
		if winner >= 0 {
			winnerName = engine.Players[winner].Name
		}
		msg := protocol.GameOverMsg{
			Winner:     winner,
			WinnerName: winnerName,
		}
		for _, c := range room.Clients {
			c.SendMsg(protocol.MsgGameOver, msg)
		}
		log.Printf("game ended: room=%s winner=%s", room.ID, winnerName)
	}

	// Send GameStart to all clients.
	for i, c := range clients {
		c.SendMsg(protocol.MsgGameStart, protocol.GameStartMsg{
			PlayerIndex: i,
			MapWidth:    cfg.Width,
			MapHeight:   cfg.Height,
			PlayerNames: playerNames,
			NumPlayers:  numPlayers,
			GeneralRow:  generals[i].Row,
			GeneralCol:  generals[i].Col,
		})
	}

	// Start the engine.
	engine.Start()
	log.Printf("game started: room=%s players=%d map=%dx%d", room.ID, numPlayers, cfg.Width, cfg.Height)

	return room
}

func (r *Room) broadcastUpdate(views map[int]*game.PlayerView) {
	finished := false
	for idx, view := range views {
		c, ok := r.Clients[idx]
		if !ok {
			continue
		}
		if view.Phase == game.PhaseFinished {
			finished = true
		}

		board := make([][]protocol.ViewTileMsg, view.Height)
		for row := 0; row < view.Height; row++ {
			board[row] = make([]protocol.ViewTileMsg, view.Width)
			for col := 0; col < view.Width; col++ {
				vt := view.Board[row][col]
				board[row][col] = protocol.ViewTileMsg{
					Visible: vt.Visible,
					Terrain: int(vt.Terrain),
					Owner:   vt.Owner,
					Army:    vt.Army,
				}
			}
		}

		scores := make([]protocol.ScoreMsg, len(view.Players))
		for i, p := range view.Players {
			scores[i] = protocol.ScoreMsg{
				Index:     p.Index,
				Name:      p.Name,
				Alive:     p.Alive,
				TileCount: p.TileCount,
				ArmyCount: p.ArmyCount,
			}
		}

		c.SendMsg(protocol.MsgGameUpdate, protocol.GameUpdateMsg{
			Turn:     view.Turn,
			Board:    board,
			Scores:   scores,
			QueueLen: r.Engine.QueueLen(idx),
		})
	}

	// Clean up after final broadcast.
	if finished && !r.done {
		r.done = true
		for _, c := range r.Clients {
			c.RoomID = ""
			c.PlayerIdx = 0
		}
		r.Clients = nil
		if r.OnDone != nil {
			r.OnDone()
		}
	}
}

// HandleDisconnect handles a client disconnecting from the game.
func (r *Room) HandleDisconnect(playerIndex int) {
	r.Engine.Surrender(playerIndex)
	delete(r.Clients, playerIndex)
	if len(r.Clients) == 0 && !r.done {
		r.done = true
		r.Engine.Stop()
		log.Printf("room %s: all players disconnected, cleaning up", r.ID)
		if r.OnDone != nil {
			r.OnDone()
		}
	}
}
