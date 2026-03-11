package protocol

import "encoding/json"

// Envelope wraps all messages with a type discriminator.
type Envelope struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// Encode creates an Envelope with the given type and marshaled payload.
func Encode(msgType string, payload interface{}) ([]byte, error) {
	p, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return json.Marshal(Envelope{Type: msgType, Payload: p})
}

// --- Client -> Server messages ---

type SetNameMsg struct {
	Name string `json:"name"`
}

type CreateLobbyMsg struct {
	Name   string `json:"name"`
	TickMs int    `json:"tick_ms,omitempty"` // 0 = default (500ms)
}

type JoinLobbyMsg struct {
	LobbyID string `json:"lobby_id"`
}

type LeaveLobbyMsg struct{}
type StartGameMsg struct{}
type ListLobbiesMsg struct{}
type ClearQueueMsg struct{}
type SurrenderMsg struct{}

type AttackMsg struct {
	FromRow   int  `json:"from_row"`
	FromCol   int  `json:"from_col"`
	Direction int  `json:"direction"` // 0=up, 1=down, 2=left, 3=right
	Split     bool `json:"split"`
}

// --- Server -> Client messages ---

type LobbyListMsg struct {
	Lobbies []LobbyInfo `json:"lobbies"`
}

type LobbyInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	PlayerCount int    `json:"player_count"`
	HostName    string `json:"host_name"`
	TickMs      int    `json:"tick_ms"`
}

type LobbyUpdateMsg struct {
	LobbyID   string   `json:"lobby_id"`
	Players   []string `json:"players"`
	HostIndex int      `json:"host_index"`
}

type GameStartMsg struct {
	PlayerIndex int      `json:"player_index"`
	MapWidth    int      `json:"map_width"`
	MapHeight   int      `json:"map_height"`
	PlayerNames []string `json:"player_names"`
	NumPlayers  int      `json:"num_players"`
	GeneralRow  int      `json:"general_row"`
	GeneralCol  int      `json:"general_col"`
}

type GameUpdateMsg struct {
	Turn     int            `json:"turn"`
	Board    [][]ViewTileMsg `json:"board"`
	Scores   []ScoreMsg     `json:"scores"`
	QueueLen int            `json:"queue_len"`
}

type ViewTileMsg struct {
	Visible bool `json:"v"`
	Terrain int  `json:"t"` // 0=empty, 1=mountain, 2=city, 3=general
	Owner   int  `json:"o"` // -1=none, -2=neutral, 0+=player
	Army    int  `json:"a"`
}

type ScoreMsg struct {
	Index     int    `json:"index"`
	Name      string `json:"name"`
	Alive     bool   `json:"alive"`
	TileCount int    `json:"tiles"`
	ArmyCount int    `json:"army"`
}

type PlayerEliminatedMsg struct {
	Eliminated int    `json:"eliminated"`
	By         int    `json:"by"`
	Name       string `json:"name"`
	ByName     string `json:"by_name"`
}

type GameOverMsg struct {
	Winner     int    `json:"winner"`
	WinnerName string `json:"winner_name"`
}

type ErrorMsg struct {
	Message string `json:"message"`
}

// Message type constants.
const (
	// Client -> Server
	MsgSetName     = "set_name"
	MsgCreateLobby = "create_lobby"
	MsgJoinLobby   = "join_lobby"
	MsgLeaveLobby  = "leave_lobby"
	MsgStartGame   = "start_game"
	MsgListLobbies = "list_lobbies"
	MsgAttack      = "attack"
	MsgClearQueue  = "clear_queue"
	MsgSurrender   = "surrender"

	// Server -> Client
	MsgLobbyList         = "lobby_list"
	MsgLobbyUpdate       = "lobby_update"
	MsgGameStart         = "game_start"
	MsgGameUpdate        = "game_update"
	MsgPlayerEliminated  = "player_eliminated"
	MsgGameOver          = "game_over"
	MsgError             = "error"
)
