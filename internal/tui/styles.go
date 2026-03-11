package tui

import "github.com/charmbracelet/lipgloss"

// Player colors (background).
var playerColors = []lipgloss.Color{
	lipgloss.Color("#2244aa"), // Player 0: blue
	lipgloss.Color("#aa2222"), // Player 1: red
	lipgloss.Color("#22aa22"), // Player 2: green
	lipgloss.Color("#aa8822"), // Player 3: orange
	lipgloss.Color("#8822aa"), // Player 4: purple
	lipgloss.Color("#22aaaa"), // Player 5: cyan
	lipgloss.Color("#aaaa22"), // Player 6: yellow
	lipgloss.Color("#aa22aa"), // Player 7: pink
}

var (
	colorMountain   = lipgloss.Color("#444444")
	colorFog        = lipgloss.Color("#1a1a1a")
	colorEmpty      = lipgloss.Color("#333333")
	colorNeutralCity = lipgloss.Color("#666622")
	colorCursor     = lipgloss.Color("#ffffff")
	colorSelected   = lipgloss.Color("#ffff00")
)

// PlayerColor returns the color for a player index.
func PlayerColor(idx int) lipgloss.Color {
	if idx >= 0 && idx < len(playerColors) {
		return playerColors[idx]
	}
	return lipgloss.Color("#555555")
}

// Tile cell dimensions (4 wide x 2 tall ≈ square in terminal).
var (
	cellWidth  = 4
	cellHeight = 2
)

func tileBG(bg lipgloss.Color) lipgloss.Style {
	return lipgloss.NewStyle().
		Width(cellWidth).
		Height(cellHeight).
		Align(lipgloss.Center).
		AlignVertical(lipgloss.Center).
		Background(bg).
		Foreground(lipgloss.Color("#ffffff"))
}

// Styles for different tile types.
var (
	StyleMountain    = tileBG(colorMountain).Foreground(lipgloss.Color("#666666"))
	StyleFog         = tileBG(colorFog).Foreground(lipgloss.Color("#333333"))
	StyleEmpty       = tileBG(colorEmpty)
	StyleNeutralCity = tileBG(colorNeutralCity)
)

// HUD styles.
var (
	StyleTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#ffffff")).
			Background(lipgloss.Color("#333399")).
			Padding(0, 1)

	StyleHUD = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#aaaaaa"))

	StyleHelp = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#666666"))

	StyleError = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#ff4444"))

	StyleSuccess = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#44ff44"))
)
