# generals.run

SSH-playable generals.io clone. Play in the browser, terminal, or over SSH.

## Architecture

Three-layer architecture with a shared game engine, WebSocket server, and multiple client frontends.

```
                    +-------------------+
                    |   Game Engine     |
                    |  internal/game/   |
                    +-------------------+
                            |
                    +-------------------+
                    | WebSocket Server  |
                    | internal/server/  |
                    +-------------------+
                     /       |        \
              Web UI     TUI Client   SSH
           (browser)   (bin/client)  (wish)
```

### Game Engine (`internal/game/`)

Pure game logic with no I/O. Tick-based simulation.

- **engine.go** — Core game loop. Processes one tick per interval: army production, move execution, elimination checks, win condition. Callbacks: `OnTick`, `OnElim`, `OnEnd`.
- **board.go** — 2D tile grid. Fog-of-war visibility computation, player view generation. Cities appear as mountains in fog.
- **mapgen.go** — Procedural map generation. Places generals with minimum distance, ~20% mountain coverage, neutral cities, BFS connectivity validation.
- **queue.go** — Thread-safe FIFO move queue per player.
- **types.go** — All game types: `Tile`, `Position`, `Direction`, `Move`, `Player`, `GameConfig`, terrain enums.

### Server (`internal/server/`)

Hub-based WebSocket server coordinating clients, lobbies, and game rooms.

- **server.go** — HTTP server. Serves `web/` static files and upgrades `/ws` to WebSocket.
- **hub.go** — Central coordinator. Routes messages, manages client lifecycle, creates/destroys lobbies and rooms.
- **client.go** — WebSocket connection wrapper. Read/write pumps with ping/pong keepalive (60s timeout).
- **lobby.go** — Pre-game waiting room. Host controls, player list, configurable tick speed.
- **room.go** — Active game room. Bridges engine callbacks to WebSocket clients. Cleans up when game ends or all players disconnect.

### Protocol (`internal/protocol/`)

- **messages.go** — All message types and envelope encoding. Client-to-server: `set_name`, `create_lobby`, `join_lobby`, `attack`, `clear_queue`, `surrender`. Server-to-client: `lobby_list`, `lobby_update`, `game_start`, `game_update`, `player_eliminated`, `game_over`.

### TUI Client (`internal/tui/`)

Bubble Tea terminal UI. Used both as a standalone binary and served over SSH.

- **app.go** — Root model. Screen management (menu/lobby/game), network connection, `NewAppWithName()` for SSH username pre-fill.
- **menu.go** — Name input, lobby browser, lobby creation with tick speed presets (Blitz 100ms to Chill 1000ms).
- **lobby.go** — Waiting room. Shows players, host can start.
- **game.go** — Game screen. Click-to-select, arrow keys to attack, `q` clears queue, `e` toggles split mode. Cursor starts on general. Local move queue tracking with arrow visualization.
- **network.go** — WebSocket manager. Connects to server, converts protocol messages to Bubble Tea messages. Must chain `WaitForMsg()` after every received message.
- **renderer.go** — Grid rendering. Square cells (4 wide x 2 tall), centered grid, queue arrow overlays, fog-of-war display.
- **styles.go** — lipgloss styles. 8 player colors, terrain colors, cell dimensions.

### Web UI (`web/index.html`)

Single-file browser client. Canvas-based game board, WebSocket connection, dark theme. Same controls as TUI: click to select, arrows/WASD to move, `q` clear queue, `e` split.

### Entrypoints

- **cmd/server/main.go** — Runs both HTTP/WS server and SSH server. Forces TrueColor for SSH sessions.
- **cmd/client/main.go** — Standalone TUI client binary.

## Building

```bash
make build          # builds bin/server and bin/client
make test           # runs all tests
make clean          # removes bin/
```

Or directly:

```bash
go build -o bin/server ./cmd/server
go build -o bin/client ./cmd/client
```

## Running Locally

```bash
# Start the server (HTTP + SSH)
./bin/server -addr :8080 -ssh :2222 -web ./web

# Browser
open http://localhost:8080

# TUI client
./bin/client -server localhost:8080

# SSH
ssh player@localhost -p 2222
```

### Server Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-addr` | `:8080` | HTTP/WebSocket listen address |
| `-ssh` | `:2222` | SSH game server listen address |
| `-web` | `web` | Path to web/ static files directory |
| `-host-key` | `.ssh/generals_run_host_key` | SSH host key path (auto-generated) |

## Production Deployment (GCE + Caddy)

The app is deployed on a Google Cloud e2-micro VM with Caddy as a reverse proxy for automatic HTTPS.

### Infrastructure

| Component | Details |
|-----------|---------|
| **VM** | `generals-run`, e2-micro, us-central1-a, Debian 12 |
| **IP** | 34.173.169.111 |
| **DNS** | `generals.run` A record (Cloudflare, DNS-only / no proxy) |
| **HTTPS** | Caddy with automatic Let's Encrypt certs |
| **Web** | https://generals.run (Caddy :443 -> localhost:8080) |
| **SSH** | `ssh <name>@generals.run` (port 22, direct) |
| **OS SSH** | Port 2222 (for server management) |

### Services on the VM

Two systemd services:

1. **generals-run.service** — The Go game server on localhost:8080 (HTTP/WS) and :22 (SSH game)
2. **caddy.service** — Reverse proxy on :80/:443, auto-HTTPS, proxies to localhost:8080

### Firewall Rules (GCE)

| Rule | Ports | Description |
|------|-------|-------------|
| `generals-run-web` | tcp:80, tcp:443 | HTTP/HTTPS for web UI |
| `generals-run-ssh-game-22` | tcp:22 | SSH game server |
| `generals-run-ssh-game` | tcp:2222 | OS management SSH |

### Deploying Updates

From the project root:

```bash
# 1. Package source
tar --exclude='.git' --exclude='bin' --exclude='.ssh' --exclude='.claude' \
  -czf /tmp/generals-run.tar.gz .

# 2. Upload to VM
gcloud compute scp /tmp/generals-run.tar.gz \
  generals-run:/tmp/generals-run.tar.gz \
  --zone=us-central1-a --project=tpu-workers \
  --scp-flag="-P 2222"

# 3. Build and restart on VM
gcloud compute ssh generals-run \
  --zone=us-central1-a --project=tpu-workers \
  --ssh-flag="-p 2222" \
  --command='
    sudo tar -xzf /tmp/generals-run.tar.gz -C /opt/generals-run && \
    cd /opt/generals-run && \
    export PATH=$PATH:/usr/local/go/bin HOME=/tmp && \
    sudo -E env "PATH=$PATH" go build -o /opt/generals-run/bin/server ./cmd/server && \
    sudo setcap cap_net_bind_service=+ep /opt/generals-run/bin/server && \
    sudo systemctl restart generals-run
  '
```

### VM Management

```bash
# SSH into the VM for debugging
gcloud compute ssh generals-run \
  --zone=us-central1-a --project=tpu-workers \
  --ssh-flag="-p 2222"

# Check service status
sudo systemctl status generals-run
sudo systemctl status caddy

# View logs
sudo journalctl -u generals-run -f
sudo journalctl -u caddy -f

# Caddy config
cat /etc/caddy/Caddyfile
# generals.run {
#     reverse_proxy localhost:8080
# }
```

### Key Files on the VM

```
/opt/generals-run/              # App root
  bin/server                    # Compiled binary
  web/index.html                # Web UI
  .ssh/host_key                 # SSH game host key
/etc/systemd/system/generals-run.service
/etc/caddy/Caddyfile
```

## Game Controls

| Key | Action |
|-----|--------|
| Click | Select tile |
| Arrow keys / WASD | Attack from selected tile |
| `e` | Toggle split mode (send half army) |
| `q` | Clear move queue |

## Room Lifecycle

1. Player creates lobby (configurable tick speed)
2. Players join lobby
3. Host starts game -> lobby deleted, room created
4. Game runs tick-based until one player remains
5. Game ends -> room cleaned up, clients released
6. All players disconnect mid-game -> engine stopped, room cleaned up
