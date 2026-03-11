package tui

import (
	"context"
	"encoding/json"
	"fmt"

	"generals.run/internal/protocol"

	tea "github.com/charmbracelet/bubbletea"
)

type screen int

const (
	screenMenu  screen = 0
	screenLobby screen = 1
	screenGame  screen = 2
)

type screenSwitch int

const (
	switchNone    screenSwitch = 0
	switchToMenu  screenSwitch = 1
	switchToLobby screenSwitch = 2
	switchToGame  screenSwitch = 3
)

// App is the root Bubble Tea model.
type App struct {
	screen     screen
	menuModel  MenuModel
	lobbyModel LobbyModel
	gameModel  GameModel
	network    *NetworkManager
	width      int
	height     int
	serverAddr string
	err        string
	ctx        context.Context // session context for cleanup on disconnect
}

// NewApp creates a new App.
func NewApp(serverAddr string) App {
	return App{
		screen:     screenMenu,
		menuModel:  NewMenuModel(),
		serverAddr: serverAddr,
	}
}

// NewAppWithName creates a new App with a pre-set player name (for SSH).
func NewAppWithName(serverAddr, name string) App {
	menu := NewMenuModel()
	menu.nameInput.SetValue(name)
	return App{
		screen:     screenMenu,
		menuModel:  menu,
		serverAddr: serverAddr,
	}
}

// NewAppWithContext creates a new App with a context for cleanup on session end.
func NewAppWithContext(serverAddr, name string, ctx context.Context) App {
	menu := NewMenuModel()
	menu.nameInput.SetValue(name)
	return App{
		screen:     screenMenu,
		menuModel:  menu,
		serverAddr: serverAddr,
		ctx:        ctx,
	}
}

func (a App) Init() tea.Cmd {
	return tea.Batch(
		a.menuModel.nameInput.Focus(),
		a.connect(),
	)
}

func (a App) connect() tea.Cmd {
	return func() tea.Msg {
		nm, err := NewNetworkManager(a.serverAddr)
		if err != nil {
			return DisconnectedMsg{Err: err}
		}
		return networkReadyMsg{nm: nm}
	}
}

type networkReadyMsg struct {
	nm *NetworkManager
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.gameModel.width = msg.Width
		a.gameModel.height = msg.Height
		return a, nil

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			if a.network != nil {
				a.network.Close()
			}
			return a, tea.Quit
		}

	case networkReadyMsg:
		a.network = msg.nm
		// When the session context is cancelled (SSH disconnect), close the websocket
		// so the server immediately detects the disconnect.
		if a.ctx != nil {
			go func() {
				<-a.ctx.Done()
				msg.nm.Close()
			}()
		}
		return a, a.network.WaitForMsg()

	case ConnectedMsg:
		if a.network != nil {
			return a, a.network.WaitForMsg()
		}
		return a, nil

	case DisconnectedMsg:
		if msg.Err != nil {
			a.err = fmt.Sprintf("connection error: %v", msg.Err)
		} else {
			a.err = "disconnected from server"
		}
		return a, nil

	case ServerMsg:
		extra := a.handleServerMsg(msg)
		if a.network != nil {
			if extra != nil {
				return a, tea.Batch(a.network.WaitForMsg(), extra)
			}
			return a, a.network.WaitForMsg()
		}
		return a, nil
	}

	// Route to current screen.
	var cmd tea.Cmd
	var sw screenSwitch

	switch a.screen {
	case screenMenu:
		a.menuModel, cmd, sw = a.menuModel.Update(msg, a.network)
	case screenLobby:
		a.lobbyModel, cmd, sw = a.lobbyModel.Update(msg, a.network)
	case screenGame:
		a.gameModel, cmd, sw = a.gameModel.Update(msg, a.network)
	}

	a.applySwitch(sw)

	return a, cmd
}

func (a *App) handleServerMsg(msg ServerMsg) tea.Cmd {
	switch msg.Type {
	case protocol.MsgLobbyList:
		var m protocol.LobbyListMsg
		json.Unmarshal(msg.Payload, &m)
		a.menuModel.SetLobbies(m.Lobbies)

	case protocol.MsgLobbyUpdate:
		var m protocol.LobbyUpdateMsg
		json.Unmarshal(msg.Payload, &m)
		bellCmd := a.lobbyModel.ApplyUpdate(m)
		a.screen = screenLobby
		return bellCmd

	case protocol.MsgGameStart:
		var m protocol.GameStartMsg
		json.Unmarshal(msg.Payload, &m)
		a.gameModel = NewGameModel(m)
		a.gameModel.width = a.width
		a.gameModel.height = a.height
		a.screen = screenGame

	case protocol.MsgGameUpdate:
		var m protocol.GameUpdateMsg
		json.Unmarshal(msg.Payload, &m)
		a.gameModel.ApplyUpdate(m)

	case protocol.MsgPlayerEliminated:
		var m protocol.PlayerEliminatedMsg
		json.Unmarshal(msg.Payload, &m)
		a.gameModel.ApplyElimination(m)

	case protocol.MsgGameOver:
		var m protocol.GameOverMsg
		json.Unmarshal(msg.Payload, &m)
		a.gameModel.ApplyGameOver(m)

	case protocol.MsgError:
		var m protocol.ErrorMsg
		json.Unmarshal(msg.Payload, &m)
		a.err = m.Message
	}
	return nil
}

func (a *App) applySwitch(sw screenSwitch) {
	switch sw {
	case switchToMenu:
		a.screen = screenMenu
		oldName := a.menuModel.nameInput.Value()
		a.menuModel = NewMenuModel()
		a.menuModel.nameSet = true
		a.menuModel.nameInput.SetValue(oldName)
		a.menuModel.nameInput.Blur()
		a.menuModel.focus = focusCreate
		a.menuModel.lobbyInput.Focus()
		// Auto-refresh lobby list
		if a.network != nil {
			a.network.Send(protocol.MsgListLobbies, protocol.ListLobbiesMsg{})
		}
	case switchToLobby:
		a.screen = screenLobby
		a.lobbyModel = NewLobbyModel(a.menuModel.nameInput.Value())
	case switchToGame:
		a.screen = screenGame
	}
}

func (a App) View() string {
	var s string

	switch a.screen {
	case screenMenu:
		s = a.menuModel.View()
	case screenLobby:
		s = a.lobbyModel.View()
	case screenGame:
		s = a.gameModel.View()
	}

	if a.err != "" && a.screen != screenGame {
		s += "\n" + StyleError.Render("  "+a.err) + "\n"
	}

	return s
}
