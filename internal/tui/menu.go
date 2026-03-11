package tui

import (
	"fmt"

	"generals.run/internal/protocol"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type menuFocus int

const (
	focusName menuFocus = iota
	focusCreate
	focusJoin
	focusLobbies
)

var tickPresets = []struct {
	Label string
	Ms    int
}{
	{"Blitz (100ms)", 100},
	{"Fast (250ms)", 250},
	{"Normal (500ms)", 500},
	{"Slow (750ms)", 750},
	{"Chill (1000ms)", 1000},
}

// MenuModel is the main menu screen.
type MenuModel struct {
	nameInput  textinput.Model
	lobbyInput textinput.Model
	focus      menuFocus
	lobbies    []protocol.LobbyInfo
	nameSet    bool
	cursor     int // cursor for lobby list
	tickIdx    int // index into tickPresets (default 2 = Normal)
	width      int
	height     int
	err        string
}

// NewMenuModel creates a new menu.
func NewMenuModel() MenuModel {
	ni := textinput.New()
	ni.Placeholder = "your name"
	ni.CharLimit = 20
	ni.Width = 20
	ni.Focus()

	li := textinput.New()
	li.Placeholder = "lobby name"
	li.CharLimit = 30
	li.Width = 20

	return MenuModel{
		nameInput:  ni,
		lobbyInput: li,
		focus:      focusName,
		tickIdx:    2, // Normal (500ms)
	}
}

func (m MenuModel) Update(msg tea.Msg, net *NetworkManager) (MenuModel, tea.Cmd, screenSwitch) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab":
			if m.nameSet {
				if m.focus == focusCreate {
					m.focus = focusLobbies
					m.lobbyInput.Blur()
				} else {
					m.focus = focusCreate
					m.lobbyInput.Focus()
				}
				// Refresh lobbies on tab switch
				if net != nil {
					net.Send(protocol.MsgListLobbies, protocol.ListLobbiesMsg{})
				}
			}
		case "r":
			if m.nameSet && m.focus == focusLobbies && net != nil {
				net.Send(protocol.MsgListLobbies, protocol.ListLobbiesMsg{})
			}
		case "enter":
			return m.handleEnter(net)
		}
	}

	var cmd tea.Cmd
	if m.focus == focusName && !m.nameSet {
		m.nameInput, cmd = m.nameInput.Update(msg)
	} else if m.focus == focusCreate {
		// Handle left/right for tick speed before passing to text input
		if kmsg, ok := msg.(tea.KeyMsg); ok {
			switch kmsg.String() {
			case "left":
				if m.tickIdx > 0 {
					m.tickIdx--
				}
				return m, nil, switchNone
			case "right":
				if m.tickIdx < len(tickPresets)-1 {
					m.tickIdx++
				}
				return m, nil, switchNone
			}
		}
		m.lobbyInput, cmd = m.lobbyInput.Update(msg)
	} else if m.focus == focusLobbies {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "j", "down":
				if m.cursor < len(m.lobbies)-1 {
					m.cursor++
				}
			case "k", "up":
				if m.cursor > 0 {
					m.cursor--
				}
			}
		}
	}

	return m, cmd, switchNone
}

func (m MenuModel) handleEnter(net *NetworkManager) (MenuModel, tea.Cmd, screenSwitch) {
	if !m.nameSet {
		name := m.nameInput.Value()
		if name == "" {
			m.err = "name cannot be empty"
			return m, nil, switchNone
		}
		m.nameSet = true
		m.err = ""
		net.Send(protocol.MsgSetName, protocol.SetNameMsg{Name: name})
		net.Send(protocol.MsgListLobbies, protocol.ListLobbiesMsg{})
		m.focus = focusCreate
		m.lobbyInput.Focus()
		m.nameInput.Blur()
		return m, nil, switchNone
	}

	if m.focus == focusCreate {
		lobbyName := m.lobbyInput.Value()
		if lobbyName == "" {
			lobbyName = m.nameInput.Value() + "'s game"
		}
		net.Send(protocol.MsgCreateLobby, protocol.CreateLobbyMsg{
			Name:   lobbyName,
			TickMs: tickPresets[m.tickIdx].Ms,
		})
		return m, nil, switchToLobby
	}

	if m.focus == focusLobbies && len(m.lobbies) > 0 {
		lobby := m.lobbies[m.cursor]
		net.Send(protocol.MsgJoinLobby, protocol.JoinLobbyMsg{LobbyID: lobby.ID})
		return m, nil, switchToLobby
	}

	return m, nil, switchNone
}

func (m *MenuModel) SetLobbies(lobbies []protocol.LobbyInfo) {
	m.lobbies = lobbies
	if m.cursor >= len(lobbies) {
		m.cursor = 0
	}
}

func (m MenuModel) View() string {
	var s string
	title := StyleTitle.Render(" generals.run ")
	s += title + "\n\n"

	if !m.nameSet {
		s += "  Enter your name:\n"
		s += "  " + m.nameInput.View() + "\n\n"
		s += StyleHelp.Render("  [enter] confirm") + "\n"
	} else {
		s += StyleHUD.Render(fmt.Sprintf("  Playing as: %s", m.nameInput.Value())) + "\n\n"

		if m.focus == focusCreate {
			s += "  > " + lipgloss.NewStyle().Bold(true).Render("Create Game") + "\n"
		} else {
			s += "    Create Game\n"
		}
		s += "    " + m.lobbyInput.View() + "\n"
		s += fmt.Sprintf("    Speed: ◀ %s ▶\n\n", tickPresets[m.tickIdx].Label)

		if m.focus == focusLobbies {
			s += "  > " + lipgloss.NewStyle().Bold(true).Render("Join Game") + "\n"
		} else {
			s += "    Join Game\n"
		}

		if len(m.lobbies) == 0 {
			s += StyleHelp.Render("    No lobbies available. Press [r] to refresh.") + "\n"
		} else {
			for i, l := range m.lobbies {
				prefix := "    "
				if m.focus == focusLobbies && i == m.cursor {
					prefix = "  > "
				}
				s += fmt.Sprintf("%s%s (%d players) - %s\n", prefix, l.Name, l.PlayerCount, l.HostName)
			}
		}

		s += "\n"
		s += StyleHelp.Render("  [tab] switch  [enter] confirm  [←/→] tick speed  [r] refresh") + "\n"
	}

	if m.err != "" {
		s += "\n" + StyleError.Render("  Error: "+m.err) + "\n"
	}

	return s
}
