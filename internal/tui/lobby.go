package tui

import (
	"fmt"

	"generals.run/internal/protocol"
	tea "github.com/charmbracelet/bubbletea"
)

// LobbyModel is the lobby waiting screen.
type LobbyModel struct {
	lobbyID   string
	players   []string
	hostIndex int
	isHost    bool
	myName    string
	err       string
}

// NewLobbyModel creates a new lobby screen.
func NewLobbyModel(myName string) LobbyModel {
	return LobbyModel{myName: myName}
}

func (m LobbyModel) Update(msg tea.Msg, net *NetworkManager) (LobbyModel, tea.Cmd, screenSwitch) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "s":
			if m.isHost {
				net.Send(protocol.MsgStartGame, protocol.StartGameMsg{})
			}
		case "l", "esc":
			net.Send(protocol.MsgLeaveLobby, protocol.LeaveLobbyMsg{})
			return m, nil, switchToMenu
		}
	}
	return m, nil, switchNone
}

func (m *LobbyModel) ApplyUpdate(msg protocol.LobbyUpdateMsg) tea.Cmd {
	prevCount := len(m.players)
	m.lobbyID = msg.LobbyID
	m.players = msg.Players
	m.hostIndex = msg.HostIndex
	m.isHost = msg.HostIndex < len(msg.Players) && msg.Players[msg.HostIndex] == m.myName
	// Bell when a new player joins.
	if len(msg.Players) > prevCount && prevCount > 0 {
		return func() tea.Msg {
			fmt.Print("\a")
			return nil
		}
	}
	return nil
}

func (m LobbyModel) View() string {
	var s string
	s += StyleTitle.Render(" Lobby ") + "\n\n"

	if m.lobbyID != "" {
		s += StyleHUD.Render(fmt.Sprintf("  Lobby ID: %s", m.lobbyID)) + "\n\n"
	}

	s += "  Players:\n"
	for i, p := range m.players {
		host := ""
		if i == m.hostIndex {
			host = " (host)"
		}
		s += fmt.Sprintf("    %d. %s%s\n", i+1, p, host)
	}
	s += "\n"

	if m.isHost {
		if len(m.players) >= 2 {
			s += StyleSuccess.Render("  [s] Start Game") + "\n"
		} else {
			s += StyleHelp.Render("  Waiting for more players...") + "\n"
		}
	} else {
		s += StyleHelp.Render("  Waiting for host to start...") + "\n"
	}

	s += StyleHelp.Render("  [l/esc] Leave Lobby") + "\n"

	if m.err != "" {
		s += "\n" + StyleError.Render("  "+m.err) + "\n"
	}

	return s
}
