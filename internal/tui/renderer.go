package tui

import (
	"fmt"
	"strings"

	"generals.run/internal/game"
	"generals.run/internal/protocol"
)

// ANSI helpers for fast rendering.
const ansiReset = "\033[0m"

// rgbTo256 converts an RGB color to the closest xterm-256 color index.
func rgbTo256(r, g, b int) int {
	// Check if it's close to a grayscale value (indices 232-255).
	// Grayscale ramp: 232=rgb(8), 233=rgb(18), ..., 255=rgb(238), step=10.
	if r == g && g == b {
		if r < 4 {
			return 16 // black
		}
		if r > 243 {
			return 231 // white
		}
		return 232 + (r-3)/10
	}
	// Map to the 6x6x6 color cube (indices 16-231).
	// Cube levels: 0, 95, 135, 175, 215, 255.
	ri := cubeIndex(r)
	gi := cubeIndex(g)
	bi := cubeIndex(b)
	return 16 + 36*ri + 6*gi + bi
}

// cubeIndex maps an 0-255 value to the nearest 6x6x6 cube index (0-5).
func cubeIndex(v int) int {
	if v < 48 {
		return 0
	}
	if v < 115 {
		return 1
	}
	return (v - 35) / 40
}

func ansiBg(hex string) string {
	r, g, b := hexToRGB(hex)
	return fmt.Sprintf("\033[48;5;%dm", rgbTo256(r, g, b))
}

func ansiFg(hex string) string {
	r, g, b := hexToRGB(hex)
	return fmt.Sprintf("\033[38;5;%dm", rgbTo256(r, g, b))
}

func hexToRGB(hex string) (int, int, int) {
	if len(hex) == 7 && hex[0] == '#' {
		hex = hex[1:]
	}
	if len(hex) != 6 {
		return 128, 128, 128
	}
	r := hexByte(hex[0])<<4 | hexByte(hex[1])
	g := hexByte(hex[2])<<4 | hexByte(hex[3])
	b := hexByte(hex[4])<<4 | hexByte(hex[5])
	return int(r), int(g), int(b)
}

func hexByte(c byte) byte {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10
	}
	return 0
}

// Pre-computed ANSI color strings for player backgrounds.
var playerBGs = []string{
	ansiBg("#2244aa"), ansiBg("#aa2222"), ansiBg("#22aa22"), ansiBg("#aa8822"),
	ansiBg("#8822aa"), ansiBg("#22aaaa"), ansiBg("#aaaa22"), ansiBg("#aa22aa"),
}

var (
	bgMountain    = ansiBg("#5c5c5c")
	bgFog         = ansiBg("#1a1a1a")
	bgEmpty       = ansiBg("#2a2a2a")
	bgNeutralCity = ansiBg("#7a7a22")
	fgWhite       = ansiFg("#ffffff")
	fgMountain    = ansiFg("#bbbbbb")
	fgGrey        = ansiFg("#888888")
	fgDarkGrey    = ansiFg("#444444")
	fgYellow      = ansiFg("#ffff00")
	ansiBold      = "\033[1m"
	ansiReverse   = "\033[7m"
)

func playerBG(idx int) string {
	if idx >= 0 && idx < len(playerBGs) {
		return playerBGs[idx]
	}
	return ansiBg("#555555")
}

// RenderGrid renders the game board as a string using direct ANSI codes.
func RenderGrid(
	update *protocol.GameUpdateMsg,
	cursor game.Position,
	selected *game.Position,
	myIndex int,
	viewportRow, viewportCol int,
	visibleRows, visibleCols int,
	queueArrows map[[2]int]string,
) string {
	if update == nil || len(update.Board) == 0 {
		return "  Waiting for game data..."
	}

	mapH := len(update.Board)
	mapW := len(update.Board[0])

	if viewportRow < 0 {
		viewportRow = 0
	}
	if viewportCol < 0 {
		viewportCol = 0
	}
	if viewportRow+visibleRows > mapH {
		viewportRow = mapH - visibleRows
		if viewportRow < 0 {
			viewportRow = 0
		}
	}
	if viewportCol+visibleCols > mapW {
		viewportCol = mapW - visibleCols
		if viewportCol < 0 {
			viewportCol = 0
		}
	}

	var b strings.Builder
	b.Grow(visibleRows * visibleCols * 30 * cellHeight)

	for r := viewportRow; r < viewportRow+visibleRows && r < mapH; r++ {
		// Each row has cellHeight terminal lines.
		for line := 0; line < cellHeight; line++ {
			if r > viewportRow || line > 0 {
				b.WriteByte('\n')
			}
			for c := viewportCol; c < viewportCol+visibleCols && c < mapW; c++ {
				tile := update.Board[r][c]
				isCursor := r == cursor.Row && c == cursor.Col
				isSel := selected != nil && r == selected.Row && c == selected.Col
				arrow := queueArrows[[2]int{r, c}]

				bg, fg, content := tileStyle(tile, myIndex, arrow)

				// Apply highlight.
				if isSel {
					b.WriteString(ansiReverse)
					b.WriteString(ansiBold)
				} else if isCursor {
					b.WriteString(ansiReverse)
				}

				b.WriteString(bg)
				b.WriteString(fg)

				// For cellHeight=2: line 0 gets arrow (if any), line 1 gets content.
				var lineContent string
				if arrow != "" && cellHeight == 2 {
					if line == 0 {
						lineContent = arrow
					} else {
						lineContent = stripArrow(content, arrow)
					}
				} else {
					if cellHeight == 1 || line == 0 {
						lineContent = content
					} else {
						lineContent = ""
					}
				}

				// Pad to cellWidth, centered.
				padded := centerPad(lineContent, cellWidth)
				b.WriteString(padded)
				b.WriteString(ansiReset)
			}
		}
	}
	return b.String()
}

// stripArrow removes the arrow prefix from combined "arrow\ncontent".
func stripArrow(content, arrow string) string {
	if strings.HasPrefix(content, arrow+"\n") {
		return content[len(arrow)+1:]
	}
	if strings.HasPrefix(content, arrow) {
		return content[len(arrow):]
	}
	return content
}

// centerPad pads s to width, centering the content.
func centerPad(s string, width int) string {
	// Count visible rune length (arrows are multi-byte but 1 display width).
	visLen := displayWidth(s)
	if visLen >= width {
		return s
	}
	left := (width - visLen) / 2
	right := width - visLen - left
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", right)
}

func displayWidth(s string) int {
	n := 0
	for _, r := range s {
		// Arrow characters are width 1 in most terminals.
		if r >= 0x2190 && r <= 0x21FF {
			n++
		} else if r > 127 {
			n++ // Assume 1 for other non-ASCII
		} else {
			n++
		}
	}
	return n
}

func tileStyle(tile protocol.ViewTileMsg, myIndex int, arrow string) (bg, fg, content string) {
	if !tile.Visible {
		if tile.Terrain == int(game.TerrainMountain) {
			return bgMountain, fgGrey, "^"
		}
		return bgFog, fgDarkGrey, "~"
	}

	terrain := game.Terrain(tile.Terrain)
	switch {
	case terrain == game.TerrainMountain:
		bg = bgMountain
		fg = fgMountain
		content = "^"
	case tile.Owner >= 0:
		bg = playerBG(tile.Owner)
		fg = fgWhite
		if terrain == game.TerrainGeneral {
			if tile.Army > 0 {
				content = fmt.Sprintf("G%d", tile.Army)
			} else {
				content = "G"
			}
		} else if terrain == game.TerrainCity {
			content = fmt.Sprintf("C%d", tile.Army)
		} else if tile.Army > 0 {
			content = fmt.Sprintf("%d", tile.Army)
		} else {
			content = "."
		}
	case tile.Owner == -2:
		bg = bgNeutralCity
		fg = fgWhite
		content = fmt.Sprintf("C%d", tile.Army)
	default:
		if terrain == game.TerrainCity {
			bg = bgNeutralCity
			fg = fgWhite
			content = fmt.Sprintf("C%d", tile.Army)
		} else {
			bg = bgEmpty
			fg = fgWhite
			content = "."
		}
	}

	if arrow != "" {
		fg = fgYellow
		if content != "" && content != "." {
			content = arrow + "\n" + content
		} else {
			content = arrow
		}
	}

	return bg, fg, content
}

// RenderHUD renders the heads-up display.
func RenderHUD(update *protocol.GameUpdateMsg, myIndex int, queueLen int, splitMode bool) string {
	if update == nil {
		return ""
	}

	var myScore protocol.ScoreMsg
	for _, s := range update.Scores {
		if s.Index == myIndex {
			myScore = s
			break
		}
	}

	splitStr := ""
	if splitMode {
		splitStr = " [SPLIT]"
	}

	hud := fmt.Sprintf("  Turn: %d  |  Army: %d  |  Land: %d  |  Queue: %d%s",
		update.Turn, myScore.ArmyCount, myScore.TileCount, queueLen, splitStr)
	return StyleHUD.Render(hud)
}

// Pre-computed ANSI 256-color foreground strings for player names.
var playerFGs = []string{
	ansiFg("#2244aa"), ansiFg("#aa2222"), ansiFg("#22aa22"), ansiFg("#aa8822"),
	ansiFg("#8822aa"), ansiFg("#22aaaa"), ansiFg("#aaaa22"), ansiFg("#aa22aa"),
}

func playerFG(idx int) string {
	if idx >= 0 && idx < len(playerFGs) {
		return playerFGs[idx]
	}
	return ansiFg("#aaaaaa")
}

// RenderScoreboard renders the scoreboard.
func RenderScoreboard(update *protocol.GameUpdateMsg, myIndex int) string {
	if update == nil {
		return ""
	}
	// Find max name length for padding.
	maxName := 0
	for _, sc := range update.Scores {
		if len(sc.Name) > maxName {
			maxName = len(sc.Name)
		}
	}

	var s string
	for _, sc := range update.Scores {
		marker := "  "
		if sc.Index == myIndex {
			marker = "> "
		}
		alive := ""
		if !sc.Alive {
			alive = " (dead)"
		}
		padded := sc.Name + strings.Repeat(" ", maxName-len(sc.Name))
		s += fmt.Sprintf("  %s%s%s%s: %d army, %d land%s\n",
			marker, playerFG(sc.Index), ansiBold, padded, sc.ArmyCount, sc.TileCount, alive)
		s = s[:len(s)-1] + ansiReset + "\n"
	}
	return s
}
