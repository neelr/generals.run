package game

import "time"

// Terrain represents the type of a tile.
type Terrain int

const (
	TerrainEmpty    Terrain = 0
	TerrainMountain Terrain = 1
	TerrainCity     Terrain = 2
	TerrainGeneral  Terrain = 3
)

const (
	OwnerNone    = -1 // Unowned tile
	OwnerNeutral = -2 // Neutral city (garrison but no player owner)
)

// Tile represents a single cell on the game board.
type Tile struct {
	Terrain Terrain
	Owner   int // Player index, or OwnerNone/OwnerNeutral
	Army    int
}

// Position represents coordinates on the board.
type Position struct {
	Row int
	Col int
}

// Direction for movement.
type Direction int

const (
	DirUp    Direction = 0
	DirDown  Direction = 1
	DirLeft  Direction = 2
	DirRight Direction = 3
)

// Delta returns the row/col offset for a direction.
func (d Direction) Delta() (int, int) {
	switch d {
	case DirUp:
		return -1, 0
	case DirDown:
		return 1, 0
	case DirLeft:
		return 0, -1
	case DirRight:
		return 0, 1
	}
	return 0, 0
}

// Move represents a single player action.
type Move struct {
	From      Position
	Direction Direction
	SplitArmy bool // If true, move only 50% of armies
}

// Player represents a player in the game.
type Player struct {
	ID        string
	Name      string
	Index     int
	General   Position
	Alive     bool
	TileCount int
	ArmyCount int
}

// GameConfig holds configuration for a game instance.
type GameConfig struct {
	Width          int
	Height         int
	NumPlayers     int
	TickDuration   time.Duration
	CityMinArmy    int
	CityMaxArmy    int
	MountainRatio  float64
	CityCount      int
	MinGeneralDist int
}

// DefaultConfig returns a GameConfig for the given number of players.
func DefaultConfig(numPlayers int) GameConfig {
	cfg := GameConfig{
		NumPlayers:     numPlayers,
		TickDuration:   500 * time.Millisecond,
		CityMinArmy:    40,
		CityMaxArmy:    50,
		MountainRatio:  0.20,
		MinGeneralDist: 15,
	}
	switch {
	case numPlayers <= 2:
		cfg.Width, cfg.Height, cfg.CityCount = 18, 18, 9
	case numPlayers <= 4:
		cfg.Width, cfg.Height, cfg.CityCount = 22, 22, 12
	case numPlayers <= 6:
		cfg.Width, cfg.Height, cfg.CityCount = 26, 26, 15
	case numPlayers <= 8:
		cfg.Width, cfg.Height, cfg.CityCount = 30, 30, 18
	default:
		// Scale for large games
		size := 30 + (numPlayers-8)*2
		cfg.Width, cfg.Height = size, size
		cfg.CityCount = 18 + (numPlayers-8)*2
		cfg.MinGeneralDist = 10 // Relax distance for crowded maps
	}
	return cfg
}

// GamePhase represents the current state of a game.
type GamePhase int

const (
	PhaseWaiting  GamePhase = 0
	PhasePlaying  GamePhase = 1
	PhaseFinished GamePhase = 2
)

// ViewTile is what a player sees for a single cell through fog of war.
type ViewTile struct {
	Visible bool
	Terrain Terrain
	Owner   int
	Army    int
}

// PlayerInfo is public score info about a player.
type PlayerInfo struct {
	Index     int
	Name      string
	Alive     bool
	TileCount int
	ArmyCount int
}

// PlayerView is the fog-of-war filtered view for a specific player.
type PlayerView struct {
	Turn    int
	Width   int
	Height  int
	Board   [][]ViewTile
	Players []PlayerInfo
	Phase   GamePhase
	Winner  int
}
