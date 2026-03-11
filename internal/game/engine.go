package game

import (
	"sync"
	"time"
)

// Engine runs the core game loop.
type Engine struct {
	mu      sync.RWMutex
	Config  GameConfig
	Board   *Board
	Players []*Player
	Queues  []*MoveQueue
	Turn    int
	Phase   GamePhase
	Winner  int

	// Callbacks
	OnTick func(turn int, views map[int]*PlayerView)
	OnElim func(eliminated, by int)
	OnEnd  func(winner int)

	ticker *time.Ticker
	stopCh chan struct{}
}

// NewEngine creates a new game engine.
func NewEngine(cfg GameConfig, board *Board, generals []Position) *Engine {
	players := make([]*Player, cfg.NumPlayers)
	queues := make([]*MoveQueue, cfg.NumPlayers)
	for i := 0; i < cfg.NumPlayers; i++ {
		players[i] = &Player{
			Index:   i,
			General: generals[i],
			Alive:   true,
		}
		queues[i] = &MoveQueue{}
	}

	return &Engine{
		Config:  cfg,
		Board:   board,
		Players: players,
		Queues:  queues,
		Turn:    0,
		Phase:   PhaseWaiting,
		Winner:  -1,
		stopCh:  make(chan struct{}),
	}
}

// Start begins the tick loop in a goroutine.
func (e *Engine) Start() {
	e.mu.Lock()
	e.Phase = PhasePlaying
	e.mu.Unlock()

	e.ticker = time.NewTicker(e.Config.TickDuration)
	go func() {
		for {
			select {
			case <-e.ticker.C:
				e.processTick()
			case <-e.stopCh:
				e.ticker.Stop()
				return
			}
		}
	}()
}

// Stop halts the game loop.
func (e *Engine) Stop() {
	select {
	case <-e.stopCh:
		// Already stopped
	default:
		close(e.stopCh)
	}
}

// QueueMove adds a move to a player's queue.
func (e *Engine) QueueMove(playerIndex int, move Move) {
	if playerIndex >= 0 && playerIndex < len(e.Queues) {
		e.Queues[playerIndex].Push(move)
	}
}

// ClearQueue clears a player's move queue.
func (e *Engine) ClearQueue(playerIndex int) {
	if playerIndex >= 0 && playerIndex < len(e.Queues) {
		e.Queues[playerIndex].Clear()
	}
}

// QueueLen returns the number of queued moves for a player.
func (e *Engine) QueueLen(playerIndex int) int {
	if playerIndex >= 0 && playerIndex < len(e.Queues) {
		return e.Queues[playerIndex].Len()
	}
	return 0
}

// processTick executes one game tick.
func (e *Engine) processTick() {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.Phase != PhasePlaying {
		return
	}

	e.Turn++

	// Army production: generals and cities +1 every tick.
	for r := 0; r < e.Board.Height; r++ {
		for c := 0; c < e.Board.Width; c++ {
			tile := &e.Board.Tiles[r][c]
			if tile.Owner >= 0 {
				if tile.Terrain == TerrainGeneral || tile.Terrain == TerrainCity {
					tile.Army++
				}
			}
		}
	}

	// Every 25 turns, ALL owned tiles get +1.
	if e.Turn%25 == 0 {
		for r := 0; r < e.Board.Height; r++ {
			for c := 0; c < e.Board.Width; c++ {
				tile := &e.Board.Tiles[r][c]
				if tile.Owner >= 0 {
					tile.Army++
				}
			}
		}
	}

	// Process one move per player.
	for i, p := range e.Players {
		if !p.Alive {
			continue
		}
		move, ok := e.Queues[i].Pop()
		if !ok {
			continue
		}
		if !e.executeMove(i, move) {
			// Invalid move: cancel remaining queue.
			e.Queues[i].Clear()
		}
	}

	// Update player stats.
	e.Board.CountPlayerStats(e.Players)

	// Check win condition and broadcast.
	e.checkWinAndBroadcast()
}

// executeMove processes a single move for a player. Returns false if the move was invalid.
func (e *Engine) executeMove(playerIndex int, move Move) bool {
	src := move.From
	if !e.Board.InBounds(src) {
		return false
	}
	tile := e.Board.At(src)
	if tile.Owner != playerIndex || tile.Army <= 1 {
		return false
	}

	dest, ok := e.Board.Adjacent(src, move.Direction)
	if !ok || !e.Board.IsPassable(dest) {
		return false
	}

	// Calculate armies to move.
	var moveArmy int
	if move.SplitArmy {
		moveArmy = tile.Army / 2
	} else {
		moveArmy = tile.Army - 1
	}
	if moveArmy <= 0 {
		return false
	}
	tile.Army -= moveArmy

	destTile := e.Board.At(dest)

	if destTile.Owner == playerIndex {
		// Moving to own tile: merge.
		destTile.Army += moveArmy
	} else {
		// Combat.
		if moveArmy > destTile.Army {
			// Attacker wins.
			remaining := moveArmy - destTile.Army
			oldOwner := destTile.Owner

			// Check if this was a general capture.
			if destTile.Terrain == TerrainGeneral && oldOwner >= 0 {
				e.eliminatePlayer(oldOwner, playerIndex)
				destTile.Terrain = TerrainCity // General becomes a city
			}

			destTile.Owner = playerIndex
			destTile.Army = remaining
		} else {
			// Defender wins (or tie).
			destTile.Army -= moveArmy
		}
	}
	return true
}

// eliminatePlayer transfers all tiles from the eliminated player to the captor.
func (e *Engine) eliminatePlayer(eliminated, captor int) {
	e.Players[eliminated].Alive = false

	// Transfer all tiles and armies.
	for r := 0; r < e.Board.Height; r++ {
		for c := 0; c < e.Board.Width; c++ {
			tile := &e.Board.Tiles[r][c]
			if tile.Owner == eliminated {
				tile.Owner = captor
				// Convert the eliminated player's general to a city.
				if tile.Terrain == TerrainGeneral {
					tile.Terrain = TerrainCity
				}
			}
		}
	}

	// Clear the eliminated player's move queue.
	e.Queues[eliminated].Clear()

	if e.OnElim != nil {
		e.OnElim(eliminated, captor)
	}
}

// checkWinAndBroadcast checks the win condition, fires callbacks, and broadcasts state.
// Must be called with e.mu held.
func (e *Engine) checkWinAndBroadcast() {
	aliveCount := 0
	lastAlive := -1
	for _, p := range e.Players {
		if p.Alive {
			aliveCount++
			lastAlive = p.Index
		}
	}
	if aliveCount <= 1 && len(e.Players) > 1 && e.Phase == PhasePlaying {
		e.Phase = PhaseFinished
		e.Winner = lastAlive
		if e.OnEnd != nil {
			e.OnEnd(lastAlive)
		}
		e.Stop()
	}

	// Compute per-player views and call OnTick.
	if e.OnTick != nil {
		views := make(map[int]*PlayerView)
		for _, p := range e.Players {
			views[p.Index] = e.Board.PlayerView(p.Index, e.Players, e.Turn, e.Phase, e.Winner)
		}
		e.OnTick(e.Turn, views)
	}
}

// Surrender allows a player to voluntarily leave the game.
// Their tiles become neutral.
func (e *Engine) Surrender(playerIndex int) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if playerIndex < 0 || playerIndex >= len(e.Players) || !e.Players[playerIndex].Alive {
		return
	}
	if e.Phase != PhasePlaying {
		return
	}

	e.Players[playerIndex].Alive = false
	for r := 0; r < e.Board.Height; r++ {
		for c := 0; c < e.Board.Width; c++ {
			tile := &e.Board.Tiles[r][c]
			if tile.Owner == playerIndex {
				tile.Owner = OwnerNone
				if tile.Terrain == TerrainGeneral {
					tile.Terrain = TerrainCity
					tile.Owner = OwnerNeutral
				}
			}
		}
	}
	e.Queues[playerIndex].Clear()

	// Immediately check win condition so the remaining player doesn't wait.
	e.checkWinAndBroadcast()
}

// GetPlayerView returns the current fog-of-war view for a player (thread-safe).
func (e *Engine) GetPlayerView(playerIndex int) *PlayerView {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.Board.PlayerView(playerIndex, e.Players, e.Turn, e.Phase, e.Winner)
}
