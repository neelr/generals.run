package tui

import (
	"fmt"
	"strings"

	"generals.run/internal/game"
	"generals.run/internal/protocol"
	tea "github.com/charmbracelet/bubbletea"
)

// queuedMove tracks a locally queued move for visualization.
type queuedMove struct {
	FromRow, FromCol int
	ToRow, ToCol     int
}

// GameModel is the in-game screen.
type GameModel struct {
	update      *protocol.GameUpdateMsg
	myIndex     int
	mapWidth    int
	mapHeight   int
	playerNames []string

	cursor      game.Position
	selected    *game.Position
	splitMode   bool
	queueLen    int
	queuedMoves []queuedMove

	// Viewport
	viewportRow int
	viewportCol int
	width       int
	height      int

	gameOver    bool
	gameOverMsg string
	elimMsg     string
}

// NewGameModel creates a new game screen.
func NewGameModel(start protocol.GameStartMsg) GameModel {
	gen := game.Position{Row: start.GeneralRow, Col: start.GeneralCol}
	m := GameModel{
		myIndex:     start.PlayerIndex,
		mapWidth:    start.MapWidth,
		mapHeight:   start.MapHeight,
		playerNames: start.PlayerNames,
		cursor:      gen,
		selected:    &gen,
	}
	m.centerViewport()
	return m
}

func (m GameModel) visibleRows() int {
	rows := (m.height - 8) / cellHeight // each game row is cellHeight terminal lines
	if rows < 5 {
		rows = 5
	}
	if rows > m.mapHeight {
		rows = m.mapHeight
	}
	return rows
}

func (m GameModel) visibleCols() int {
	cols := (m.width) / cellWidth
	if cols < 5 {
		cols = 5
	}
	if cols > m.mapWidth {
		cols = m.mapWidth
	}
	return cols
}

func (m *GameModel) centerViewport() {
	vr := m.cursor.Row - m.visibleRows()/2
	vc := m.cursor.Col - m.visibleCols()/2
	if vr < 0 {
		vr = 0
	}
	if vc < 0 {
		vc = 0
	}
	if vr+m.visibleRows() > m.mapHeight {
		vr = m.mapHeight - m.visibleRows()
		if vr < 0 {
			vr = 0
		}
	}
	if vc+m.visibleCols() > m.mapWidth {
		vc = m.mapWidth - m.visibleCols()
		if vc < 0 {
			vc = 0
		}
	}
	m.viewportRow = vr
	m.viewportCol = vc
}

func (m GameModel) Update(msg tea.Msg, net *NetworkManager) (GameModel, tea.Cmd, screenSwitch) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.gameOver {
			switch msg.String() {
			case "enter", "q", "esc":
				return m, nil, switchToMenu
			}
			return m, nil, switchNone
		}
		return m.handleKey(msg, net)
	case tea.MouseMsg:
		if !m.gameOver && msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
			return m.handleClick(msg)
		}
	}
	return m, nil, switchNone
}

func (m GameModel) handleClick(msg tea.MouseMsg) (GameModel, tea.Cmd, screenSwitch) {
	// Convert terminal coords to grid coords.
	// Layout: line 0 = HUD, then grid starts at line 1.
	hudLines := 1
	gridWidthChars := m.visibleCols() * cellWidth
	leftPad := 0
	if m.width > gridWidthChars {
		leftPad = (m.width - gridWidthChars) / 2
	}

	col := (msg.X - leftPad) / cellWidth + m.viewportCol
	row := (msg.Y - hudLines) / cellHeight + m.viewportRow

	if row >= 0 && row < m.mapHeight && col >= 0 && col < m.mapWidth {
		pos := game.Position{Row: row, Col: col}
		m.cursor = pos
		m.selected = &pos
	}
	return m, nil, switchNone
}

func (m GameModel) handleKey(msg tea.KeyMsg, net *NetworkManager) (GameModel, tea.Cmd, screenSwitch) {
	key := msg.String()

	// Movement keys.
	var dir game.Direction
	moved := false
	switch key {
	case "up", "w", "k":
		dir = game.DirUp
		moved = true
	case "down", "s", "j":
		dir = game.DirDown
		moved = true
	case "left", "a", "h":
		dir = game.DirLeft
		moved = true
	case "right", "d", "l":
		dir = game.DirRight
		moved = true
	}

	if moved && m.selected != nil {
		// Send an attack command from the selected tile.
		net.Send(protocol.MsgAttack, protocol.AttackMsg{
			FromRow:   m.selected.Row,
			FromCol:   m.selected.Col,
			Direction: int(dir),
			Split:     m.splitMode,
		})
		// Split only applies to the next move.
		m.splitMode = false
		// Track the queued move for visualization.
		dr, dc := dir.Delta()
		newPos := game.Position{Row: m.selected.Row + dr, Col: m.selected.Col + dc}
		if newPos.Row >= 0 && newPos.Row < m.mapHeight && newPos.Col >= 0 && newPos.Col < m.mapWidth {
			m.queuedMoves = append(m.queuedMoves, queuedMove{
				FromRow: m.selected.Row, FromCol: m.selected.Col,
				ToRow: newPos.Row, ToCol: newPos.Col,
			})
			m.selected = &newPos
			m.cursor = newPos
		}
		m.queueLen++
		m.centerViewport()
		return m, nil, switchNone
	}

	switch key {
	case "e":
		m.splitMode = !m.splitMode

	case "q":
		net.Send(protocol.MsgClearQueue, protocol.ClearQueueMsg{})
		m.queueLen = 0
		m.queuedMoves = nil
	}

	return m, nil, switchNone
}

func (m *GameModel) ApplyUpdate(msg protocol.GameUpdateMsg) {
	m.update = &msg
	// Trim processed moves from front of local queue.
	if msg.QueueLen < len(m.queuedMoves) {
		m.queuedMoves = m.queuedMoves[len(m.queuedMoves)-msg.QueueLen:]
	}
	if msg.QueueLen == 0 {
		m.queuedMoves = nil
	}
	m.queueLen = msg.QueueLen
}

func (m *GameModel) ApplyElimination(msg protocol.PlayerEliminatedMsg) {
	if msg.Eliminated == m.myIndex {
		m.elimMsg = fmt.Sprintf("You were eliminated by %s!", msg.ByName)
	} else {
		m.elimMsg = fmt.Sprintf("%s was eliminated by %s!", msg.Name, msg.ByName)
	}
}

func (m *GameModel) ApplyGameOver(msg protocol.GameOverMsg) {
	m.gameOver = true
	if msg.Winner == m.myIndex {
		m.gameOverMsg = "You won!"
	} else {
		m.gameOverMsg = fmt.Sprintf("%s won!", msg.WinnerName)
	}
}

func (m GameModel) View() string {
	var s string

	// HUD.
	s += RenderHUD(m.update, m.myIndex, m.queueLen, m.splitMode) + "\n"

	// Build queue arrows map.
	arrows := make(map[[2]int]string)
	for _, qm := range m.queuedMoves {
		dr := qm.ToRow - qm.FromRow
		dc := qm.ToCol - qm.FromCol
		var arrow string
		switch {
		case dr == -1:
			arrow = "↑"
		case dr == 1:
			arrow = "↓"
		case dc == -1:
			arrow = "←"
		case dc == 1:
			arrow = "→"
		}
		arrows[[2]int{qm.FromRow, qm.FromCol}] = arrow
	}

	// Grid (centered).
	grid := RenderGrid(
		m.update,
		m.cursor,
		m.selected,
		m.myIndex,
		m.viewportRow, m.viewportCol,
		m.visibleRows(), m.visibleCols(),
		arrows,
	)
	if m.width > 0 {
		gridWidth := m.visibleCols() * cellWidth
		pad := (m.width - gridWidth) / 2
		if pad < 0 {
			pad = 0
		}
		prefix := strings.Repeat(" ", pad)
		lines := strings.Split(grid, "\n")
		for i, l := range lines {
			lines[i] = prefix + l
		}
		s += strings.Join(lines, "\n") + "\n"
	} else {
		s += grid + "\n"
	}

	// Scoreboard.
	s += RenderScoreboard(m.update, m.myIndex) + "\n"

	// Elimination message.
	if m.elimMsg != "" {
		s += StyleError.Render("  "+m.elimMsg) + "\n"
	}

	// Game over.
	if m.gameOver {
		s += "\n\033[5m" + StyleTitle.Render(" "+m.gameOverMsg+" ") + "\033[0m\n"
		s += StyleHelp.Render("  [enter] return to menu") + "\n"
	} else {
		// Help.
		s += StyleHelp.Render("  [arrows/wasd] move  [click] select  [e] split  [z] clear queue  [q] quit") + "\n"
	}

	return s
}
