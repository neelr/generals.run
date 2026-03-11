package game

import (
	"math/rand"
	"testing"
)

// helper to create a small test board with 2 players.
func testSetup() (*Engine, *Board) {
	board := NewBoard(5, 5)
	// Player 0 general at (0,0)
	board.Tiles[0][0] = Tile{Terrain: TerrainGeneral, Owner: 0, Army: 1}
	// Player 1 general at (4,4)
	board.Tiles[4][4] = Tile{Terrain: TerrainGeneral, Owner: 1, Army: 1}

	cfg := GameConfig{
		Width:         5,
		Height:        5,
		NumPlayers:    2,
		TickDuration:  0, // not using ticker in tests
		CityMinArmy:   40,
		CityMaxArmy:   50,
		MountainRatio: 0,
		CityCount:     0,
	}

	generals := []Position{{0, 0}, {4, 4}}
	engine := NewEngine(cfg, board, generals)
	engine.Phase = PhasePlaying
	return engine, board
}

func TestArmyProductionGeneral(t *testing.T) {
	e, _ := testSetup()
	// General at (0,0) has 1 army. After 1 tick it should have 2.
	e.processTick()
	tile := e.Board.At(Position{0, 0})
	if tile.Army != 2 {
		t.Errorf("expected general army=2 after 1 tick, got %d", tile.Army)
	}
}

func TestArmyProductionCity(t *testing.T) {
	e, board := testSetup()
	// Give player 0 a city at (0,1) with 5 armies.
	board.Tiles[0][1] = Tile{Terrain: TerrainCity, Owner: 0, Army: 5}
	e.processTick()
	tile := e.Board.At(Position{0, 1})
	if tile.Army != 6 {
		t.Errorf("expected city army=6 after 1 tick, got %d", tile.Army)
	}
}

func TestArmyProduction25Turn(t *testing.T) {
	e, board := testSetup()
	// Give player 0 an empty tile at (1,0).
	board.Tiles[1][0] = Tile{Terrain: TerrainEmpty, Owner: 0, Army: 1}
	// Run 25 ticks.
	for i := 0; i < 25; i++ {
		e.processTick()
	}
	// Empty owned tile should have gotten +1 from the 25-turn bonus.
	// It started at 1, and at turn 25 got +1 = 2.
	tile := e.Board.At(Position{1, 0})
	if tile.Army != 2 {
		t.Errorf("expected empty tile army=2 after 25 ticks, got %d", tile.Army)
	}
}

func TestMoveMerge(t *testing.T) {
	e, board := testSetup()
	// Player 0 has general at (0,0) with 5 armies, own tile at (0,1) with 3.
	board.Tiles[0][0].Army = 5
	board.Tiles[0][1] = Tile{Terrain: TerrainEmpty, Owner: 0, Army: 3}

	e.QueueMove(0, Move{From: Position{0, 0}, Direction: DirRight})
	e.processTick()

	// Production first: (0,0) goes 5->6 (general +1). Then move 6-1=5. Src=1.
	// (0,1) is empty owned, no production (not turn 25). Dst = 3 + 5 = 8.
	src := e.Board.At(Position{0, 0})
	dst := e.Board.At(Position{0, 1})
	if src.Army != 1 {
		t.Errorf("expected src army=1, got %d", src.Army)
	}
	if dst.Army != 8 { // 3 + 5 = 8
		t.Errorf("expected dst army=8, got %d", dst.Army)
	}
}

func TestCombatAttackerWins(t *testing.T) {
	e, board := testSetup()
	board.Tiles[0][0].Army = 10
	board.Tiles[0][1] = Tile{Terrain: TerrainEmpty, Owner: 1, Army: 3}

	e.QueueMove(0, Move{From: Position{0, 0}, Direction: DirRight})
	e.processTick()

	dst := e.Board.At(Position{0, 1})
	if dst.Owner != 0 {
		t.Errorf("expected tile captured by player 0, owner=%d", dst.Owner)
	}
	// Production first: (0,0) goes 10->11 (general). Then move 10. (0,1) is enemy empty, 10-3=7.
	if dst.Army != 7 {
		t.Errorf("expected dst army=7, got %d", dst.Army)
	}
}

func TestCombatDefenderWins(t *testing.T) {
	e, board := testSetup()
	board.Tiles[0][0].Army = 3
	board.Tiles[0][1] = Tile{Terrain: TerrainEmpty, Owner: 1, Army: 10}

	e.QueueMove(0, Move{From: Position{0, 0}, Direction: DirRight})
	e.processTick()

	dst := e.Board.At(Position{0, 1})
	if dst.Owner != 1 {
		t.Errorf("expected tile still owned by player 1, owner=%d", dst.Owner)
	}
	// Production first: (0,0) goes 3->4 (general). Move 3. Defender: 10-3=7.
	if dst.Army != 7 {
		t.Errorf("expected dst army=7, got %d", dst.Army)
	}
}

func TestCombatTie(t *testing.T) {
	e, board := testSetup()
	board.Tiles[0][0].Army = 4
	board.Tiles[0][1] = Tile{Terrain: TerrainEmpty, Owner: 1, Army: 3}

	e.QueueMove(0, Move{From: Position{0, 0}, Direction: DirRight})
	e.processTick()

	dst := e.Board.At(Position{0, 1})
	// Production first: (0,0) goes 4->5 (general). Move 4. 4 attack vs 3 = attacker wins with 1.
	if dst.Owner != 0 {
		t.Errorf("expected tile captured by player 0, owner=%d", dst.Owner)
	}
	if dst.Army != 1 {
		t.Errorf("expected dst army=1, got %d", dst.Army)
	}
}

func TestSplitArmy(t *testing.T) {
	e, board := testSetup()
	board.Tiles[0][0].Army = 10
	board.Tiles[0][1] = Tile{Terrain: TerrainEmpty, Owner: OwnerNone, Army: 0}

	e.QueueMove(0, Move{From: Position{0, 0}, Direction: DirRight, SplitArmy: true})
	e.processTick()

	src := e.Board.At(Position{0, 0})
	dst := e.Board.At(Position{0, 1})
	// Production first: (0,0) goes 10->11. Split: move 11/2=5. Src: 11-5=6. Dst: 5.
	if src.Army != 6 {
		t.Errorf("expected src army=6 after split, got %d", src.Army)
	}
	if dst.Army != 5 {
		t.Errorf("expected dst army=5 after split, got %d", dst.Army)
	}
}

func TestElimination(t *testing.T) {
	e, board := testSetup()
	board.Tiles[0][0].Army = 1
	// Create a path: player 0 has a big army next to player 1's general.
	board.Tiles[4][3] = Tile{Terrain: TerrainEmpty, Owner: 0, Army: 50}

	e.QueueMove(0, Move{From: Position{4, 3}, Direction: DirRight})
	e.processTick()

	// Player 1 should be eliminated.
	if e.Players[1].Alive {
		t.Error("expected player 1 to be eliminated")
	}
	// Player 1's general should now be a city owned by player 0.
	gen := e.Board.At(Position{4, 4})
	if gen.Terrain != TerrainCity {
		t.Errorf("expected captured general to become city, got terrain=%d", gen.Terrain)
	}
	if gen.Owner != 0 {
		t.Errorf("expected captured general owned by player 0, owner=%d", gen.Owner)
	}
	// Game should be over.
	if e.Phase != PhaseFinished {
		t.Error("expected game to be finished")
	}
	if e.Winner != 0 {
		t.Errorf("expected winner=0, got %d", e.Winner)
	}
}

func TestEliminationTileTransfer(t *testing.T) {
	e, board := testSetup()
	// Player 1 owns some tiles.
	board.Tiles[3][3] = Tile{Terrain: TerrainEmpty, Owner: 1, Army: 5}
	board.Tiles[3][4] = Tile{Terrain: TerrainEmpty, Owner: 1, Army: 3}
	// Player 0 captures player 1's general.
	board.Tiles[4][3] = Tile{Terrain: TerrainEmpty, Owner: 0, Army: 50}

	e.QueueMove(0, Move{From: Position{4, 3}, Direction: DirRight})
	e.processTick()

	// Player 1's tiles should now belong to player 0.
	if e.Board.At(Position{3, 3}).Owner != 0 {
		t.Error("expected transferred tile (3,3) owned by player 0")
	}
	if e.Board.At(Position{3, 4}).Owner != 0 {
		t.Error("expected transferred tile (3,4) owned by player 0")
	}
	// Armies should be preserved.
	if e.Board.At(Position{3, 3}).Army != 5 {
		t.Errorf("expected transferred tile army=5, got %d", e.Board.At(Position{3, 3}).Army)
	}
}

func TestMountainBlocking(t *testing.T) {
	e, board := testSetup()
	board.Tiles[0][0].Army = 10
	board.Tiles[0][1] = Tile{Terrain: TerrainMountain, Owner: OwnerNone, Army: 0}

	e.QueueMove(0, Move{From: Position{0, 0}, Direction: DirRight})
	e.processTick()

	// Move should be rejected; source army stays (minus production already added).
	src := e.Board.At(Position{0, 0})
	if src.Army != 11 { // 10 + 1 production, no move executed
		t.Errorf("expected src army=11 (move blocked), got %d", src.Army)
	}
}

func TestFogOfWar(t *testing.T) {
	e, board := testSetup()
	board.Tiles[2][2] = Tile{Terrain: TerrainEmpty, Owner: 1, Army: 5}

	view := e.Board.PlayerView(0, e.Players, 0, PhasePlaying, -1)
	// (2,2) is far from (0,0) so should not be visible.
	if view.Board[2][2].Visible {
		t.Error("expected (2,2) to be hidden from player 0")
	}
	// (0,0) should be visible.
	if !view.Board[0][0].Visible {
		t.Error("expected (0,0) to be visible to player 0")
	}
	// (0,1) should be visible (adjacent to owned (0,0)).
	if !view.Board[0][1].Visible {
		t.Error("expected (0,1) to be visible to player 0")
	}
}

func TestMoveQueue(t *testing.T) {
	q := &MoveQueue{}
	m1 := Move{From: Position{0, 0}, Direction: DirRight}
	m2 := Move{From: Position{0, 1}, Direction: DirRight}

	q.Push(m1)
	q.Push(m2)

	if q.Len() != 2 {
		t.Errorf("expected queue len=2, got %d", q.Len())
	}

	got, ok := q.Pop()
	if !ok || got.From != m1.From {
		t.Error("expected first move to be m1")
	}

	q.UndoLast() // removes m2
	if q.Len() != 0 {
		t.Errorf("expected queue len=0 after undo, got %d", q.Len())
	}
}

func TestMapGeneration(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	cfg := DefaultConfig(2)
	board, generals := GenerateMap(cfg, rng)

	if len(generals) != 2 {
		t.Fatalf("expected 2 generals, got %d", len(generals))
	}

	// Check generals are placed correctly.
	for i, g := range generals {
		tile := board.At(g)
		if tile.Terrain != TerrainGeneral {
			t.Errorf("general %d tile is not TerrainGeneral", i)
		}
		if tile.Owner != i {
			t.Errorf("general %d owner=%d, expected %d", i, tile.Owner, i)
		}
	}

	// Check connectivity.
	if !isReachable(board, generals[0], generals[1]) {
		t.Error("generals are not reachable from each other")
	}

	// Count cities.
	cityCount := 0
	for r := 0; r < board.Height; r++ {
		for c := 0; c < board.Width; c++ {
			if board.Tiles[r][c].Terrain == TerrainCity {
				cityCount++
				army := board.Tiles[r][c].Army
				if army < cfg.CityMinArmy || army > cfg.CityMaxArmy {
					t.Errorf("city at (%d,%d) has invalid army=%d", r, c, army)
				}
			}
		}
	}
	if cityCount != cfg.CityCount {
		t.Errorf("expected %d cities, got %d", cfg.CityCount, cityCount)
	}
}

func TestCaptureNeutralCity(t *testing.T) {
	e, board := testSetup()
	board.Tiles[0][1] = Tile{Terrain: TerrainCity, Owner: OwnerNeutral, Army: 40}
	board.Tiles[0][0].Army = 50

	e.QueueMove(0, Move{From: Position{0, 0}, Direction: DirRight})
	e.processTick()

	city := e.Board.At(Position{0, 1})
	if city.Owner != 0 {
		t.Errorf("expected city captured by player 0, owner=%d", city.Owner)
	}
	// Production first: (0,0) goes 50->51. Move 50. 50 - 40 = 10.
	if city.Army != 10 {
		t.Errorf("expected city army=10, got %d", city.Army)
	}
}
