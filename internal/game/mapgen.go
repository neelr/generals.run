package game

import "math/rand"

// GenerateMap creates a randomized game board with the given config.
// Returns the board and a slice of general positions (indexed by player).
func GenerateMap(cfg GameConfig, rng *rand.Rand) (*Board, []Position) {
	board := NewBoard(cfg.Width, cfg.Height)
	generals := make([]Position, 0, cfg.NumPlayers)

	// Step 1: Place generals with minimum BFS distance between them.
	for i := 0; i < cfg.NumPlayers; i++ {
		placed := false
		for attempts := 0; attempts < 500; attempts++ {
			pos := Position{
				Row: rng.Intn(cfg.Height),
				Col: rng.Intn(cfg.Width),
			}
			if board.At(pos).Terrain != TerrainEmpty {
				continue
			}
			valid := true
			for _, g := range generals {
				if manhattanDist(pos, g) < cfg.MinGeneralDist {
					valid = false
					break
				}
			}
			if valid {
				board.At(pos).Terrain = TerrainGeneral
				board.At(pos).Owner = i
				board.At(pos).Army = 1
				generals = append(generals, pos)
				placed = true
				break
			}
		}
		// If we couldn't place with full distance, relax and retry
		if !placed {
			for attempts := 0; attempts < 500; attempts++ {
				pos := Position{
					Row: rng.Intn(cfg.Height),
					Col: rng.Intn(cfg.Width),
				}
				if board.At(pos).Terrain != TerrainEmpty {
					continue
				}
				minDist := cfg.MinGeneralDist / 2
				valid := true
				for _, g := range generals {
					if manhattanDist(pos, g) < minDist {
						valid = false
						break
					}
				}
				if valid {
					board.At(pos).Terrain = TerrainGeneral
					board.At(pos).Owner = i
					board.At(pos).Army = 1
					generals = append(generals, pos)
					break
				}
			}
		}
	}

	// Step 2: Place mountains (~20% of empty tiles).
	for r := 0; r < cfg.Height; r++ {
		for c := 0; c < cfg.Width; c++ {
			if board.Tiles[r][c].Terrain != TerrainEmpty {
				continue
			}
			if rng.Float64() < cfg.MountainRatio {
				board.Tiles[r][c].Terrain = TerrainMountain
			}
		}
	}

	// Step 3: Ensure connectivity between all generals.
	ensureConnectivity(board, generals)

	// Step 4: Place neutral cities.
	citiesPlaced := 0
	// First ensure at least 1 city near each general (within BFS radius 6).
	for _, g := range generals {
		if citiesPlaced >= cfg.CityCount {
			break
		}
		if placeCityNear(board, g, 6, rng, cfg) {
			citiesPlaced++
		}
	}
	// Fill remaining city quota randomly.
	for citiesPlaced < cfg.CityCount {
		pos := Position{
			Row: rng.Intn(cfg.Height),
			Col: rng.Intn(cfg.Width),
		}
		if board.Tiles[pos.Row][pos.Col].Terrain != TerrainEmpty {
			continue
		}
		board.Tiles[pos.Row][pos.Col].Terrain = TerrainCity
		board.Tiles[pos.Row][pos.Col].Owner = OwnerNeutral
		board.Tiles[pos.Row][pos.Col].Army = cfg.CityMinArmy + rng.Intn(cfg.CityMaxArmy-cfg.CityMinArmy+1)
		citiesPlaced++
	}

	return board, generals
}

func manhattanDist(a, b Position) int {
	dr := a.Row - b.Row
	dc := a.Col - b.Col
	if dr < 0 {
		dr = -dr
	}
	if dc < 0 {
		dc = -dc
	}
	return dr + dc
}

// bfsPath finds the shortest path from start to end, treating mountains as passable
// (for connectivity purposes). Returns the path (excluding start) or nil if unreachable.
func bfsPath(board *Board, start, end Position) []Position {
	type node struct {
		pos  Position
		prev int // index in visited slice
	}
	visited := make([][]bool, board.Height)
	for r := range visited {
		visited[r] = make([]bool, board.Width)
	}
	queue := []node{{pos: start, prev: -1}}
	history := []node{{pos: start, prev: -1}}
	visited[start.Row][start.Col] = true

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		if cur.pos == end {
			// Reconstruct path
			var path []Position
			idx := len(history) - 1
			for idx >= 0 {
				if history[idx].pos == cur.pos {
					break
				}
				idx--
			}
			// Trace back through history
			path = nil
			i := idx
			for i >= 0 {
				path = append([]Position{history[i].pos}, path...)
				i = history[i].prev
			}
			// Remove start from path
			if len(path) > 0 {
				path = path[1:]
			}
			return path
		}

		for _, n := range board.Neighbors(cur.pos) {
			if !visited[n.Row][n.Col] {
				visited[n.Row][n.Col] = true
				prevIdx := len(history) - 1
				// Find current node's index in history
				for k := len(history) - 1; k >= 0; k-- {
					if history[k].pos == cur.pos {
						prevIdx = k
						break
					}
				}
				nn := node{pos: n, prev: prevIdx}
				queue = append(queue, nn)
				history = append(history, nn)
			}
		}
	}
	return nil
}

// ensureConnectivity verifies all generals can reach each other on passable tiles.
// If not, it removes mountains along the BFS path (treating mountains as passable) to create a path.
func ensureConnectivity(board *Board, generals []Position) {
	if len(generals) < 2 {
		return
	}
	for i := 1; i < len(generals); i++ {
		if !isReachable(board, generals[0], generals[i]) {
			// Find path treating mountains as passable and carve it
			path := bfsPath(board, generals[0], generals[i])
			for _, p := range path {
				if board.Tiles[p.Row][p.Col].Terrain == TerrainMountain {
					board.Tiles[p.Row][p.Col].Terrain = TerrainEmpty
				}
			}
		}
	}
}

// isReachable checks if two positions can reach each other through passable tiles.
func isReachable(board *Board, start, end Position) bool {
	visited := make([][]bool, board.Height)
	for r := range visited {
		visited[r] = make([]bool, board.Width)
	}
	queue := []Position{start}
	visited[start.Row][start.Col] = true

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur == end {
			return true
		}
		for _, n := range board.Neighbors(cur) {
			if !visited[n.Row][n.Col] && board.IsPassable(n) {
				visited[n.Row][n.Col] = true
				queue = append(queue, n)
			}
		}
	}
	return false
}

// placeCityNear places a city within BFS radius of the given position on passable empty tiles.
func placeCityNear(board *Board, near Position, radius int, rng *rand.Rand, cfg GameConfig) bool {
	// Collect all empty passable tiles within radius
	var candidates []Position
	visited := make([][]bool, board.Height)
	for r := range visited {
		visited[r] = make([]bool, board.Width)
	}

	type bfsNode struct {
		pos  Position
		dist int
	}
	queue := []bfsNode{{pos: near, dist: 0}}
	visited[near.Row][near.Col] = true

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur.dist > radius {
			continue
		}
		if cur.pos != near && board.Tiles[cur.pos.Row][cur.pos.Col].Terrain == TerrainEmpty {
			candidates = append(candidates, cur.pos)
		}
		if cur.dist < radius {
			for _, n := range board.Neighbors(cur.pos) {
				if !visited[n.Row][n.Col] && board.IsPassable(n) {
					visited[n.Row][n.Col] = true
					queue = append(queue, bfsNode{pos: n, dist: cur.dist + 1})
				}
			}
		}
	}

	if len(candidates) == 0 {
		return false
	}
	pos := candidates[rng.Intn(len(candidates))]
	board.Tiles[pos.Row][pos.Col].Terrain = TerrainCity
	board.Tiles[pos.Row][pos.Col].Owner = OwnerNeutral
	board.Tiles[pos.Row][pos.Col].Army = cfg.CityMinArmy + rng.Intn(cfg.CityMaxArmy-cfg.CityMinArmy+1)
	return true
}
