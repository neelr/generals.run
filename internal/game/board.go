package game

// Board encapsulates the 2D grid.
type Board struct {
	Width  int
	Height int
	Tiles  [][]Tile // [row][col]
}

// NewBoard creates an empty board.
func NewBoard(width, height int) *Board {
	tiles := make([][]Tile, height)
	for r := range tiles {
		tiles[r] = make([]Tile, width)
		for c := range tiles[r] {
			tiles[r][c] = Tile{
				Terrain: TerrainEmpty,
				Owner:   OwnerNone,
				Army:    0,
			}
		}
	}
	return &Board{Width: width, Height: height, Tiles: tiles}
}

// At returns a pointer to the tile at the given position.
func (b *Board) At(pos Position) *Tile {
	return &b.Tiles[pos.Row][pos.Col]
}

// InBounds checks if a position is within the board.
func (b *Board) InBounds(pos Position) bool {
	return pos.Row >= 0 && pos.Row < b.Height && pos.Col >= 0 && pos.Col < b.Width
}

// Adjacent returns the position in the given direction and whether it's in bounds.
func (b *Board) Adjacent(pos Position, dir Direction) (Position, bool) {
	dr, dc := dir.Delta()
	next := Position{Row: pos.Row + dr, Col: pos.Col + dc}
	return next, b.InBounds(next)
}

// Neighbors returns all orthogonal neighbors that are in bounds.
func (b *Board) Neighbors(pos Position) []Position {
	var result []Position
	for d := Direction(0); d <= DirRight; d++ {
		if next, ok := b.Adjacent(pos, d); ok {
			result = append(result, next)
		}
	}
	return result
}

// IsPassable checks if a tile can be moved onto (not a mountain).
func (b *Board) IsPassable(pos Position) bool {
	return b.InBounds(pos) && b.Tiles[pos.Row][pos.Col].Terrain != TerrainMountain
}

// mooreOffsets are the 8 surrounding cells (Moore neighborhood).
var mooreOffsets = [8][2]int{
	{-1, -1}, {-1, 0}, {-1, 1},
	{0, -1}, {0, 1},
	{1, -1}, {1, 0}, {1, 1},
}

// ComputeVisibility returns a visibility mask for the given player.
// A tile is visible if it is owned by the player or within the Moore neighborhood
// (8 surrounding cells including diagonals) of an owned tile.
func (b *Board) ComputeVisibility(playerIndex int) [][]bool {
	vis := make([][]bool, b.Height)
	for r := range vis {
		vis[r] = make([]bool, b.Width)
	}
	for r := 0; r < b.Height; r++ {
		for c := 0; c < b.Width; c++ {
			if b.Tiles[r][c].Owner == playerIndex {
				vis[r][c] = true
				for _, d := range mooreOffsets {
					nr, nc := r+d[0], c+d[1]
					if nr >= 0 && nr < b.Height && nc >= 0 && nc < b.Width {
						vis[nr][nc] = true
					}
				}
			}
		}
	}
	return vis
}

// PlayerView generates the fog-of-war filtered view for a specific player.
func (b *Board) PlayerView(playerIndex int, players []*Player, turn int, phase GamePhase, winner int) *PlayerView {
	revealAll := phase == PhaseFinished
	vis := b.ComputeVisibility(playerIndex)

	board := make([][]ViewTile, b.Height)
	for r := 0; r < b.Height; r++ {
		board[r] = make([]ViewTile, b.Width)
		for c := 0; c < b.Width; c++ {
			tile := b.Tiles[r][c]
			if revealAll || vis[r][c] {
				board[r][c] = ViewTile{
					Visible: true,
					Terrain: tile.Terrain,
					Owner:   tile.Owner,
					Army:    tile.Army,
				}
			} else {
				// In fog: mountains and cities look identical (obstacles)
				vt := ViewTile{
					Visible: false,
					Terrain: TerrainEmpty,
					Owner:   OwnerNone,
					Army:    0,
				}
				if tile.Terrain == TerrainMountain || tile.Terrain == TerrainCity {
					vt.Terrain = TerrainMountain
				}
				board[r][c] = vt
			}
		}
	}

	infos := make([]PlayerInfo, len(players))
	for i, p := range players {
		infos[i] = PlayerInfo{
			Index:     p.Index,
			Name:      p.Name,
			Alive:     p.Alive,
			TileCount: p.TileCount,
			ArmyCount: p.ArmyCount,
		}
	}

	return &PlayerView{
		Turn:    turn,
		Width:   b.Width,
		Height:  b.Height,
		Board:   board,
		Players: infos,
		Phase:   phase,
		Winner:  winner,
	}
}

// CountPlayerStats recalculates tile count and army count for all players.
func (b *Board) CountPlayerStats(players []*Player) {
	for _, p := range players {
		p.TileCount = 0
		p.ArmyCount = 0
	}
	for r := 0; r < b.Height; r++ {
		for c := 0; c < b.Width; c++ {
			tile := b.Tiles[r][c]
			if tile.Owner >= 0 && tile.Owner < len(players) {
				players[tile.Owner].TileCount++
				players[tile.Owner].ArmyCount += tile.Army
			}
		}
	}
}
