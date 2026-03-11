package server

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

// Server is the HTTP/WebSocket server.
type Server struct {
	hub      *Hub
	upgrader websocket.Upgrader
	addr     string
	webDir   string // path to web/ directory for static files
}

// NewServer creates a new Server.
func NewServer(addr, webDir string) *Server {
	hub := NewHub()
	return &Server{
		hub:    hub,
		addr:   addr,
		webDir: webDir,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

// Run starts the server.
func (s *Server) Run() error {
	go s.hub.Run()

	mux := http.NewServeMux()
	mux.HandleFunc("/ws", s.handleWS)
	mux.Handle("/", http.FileServer(http.Dir(s.webDir)))
	log.Printf("server listening on %s (web UI at http://localhost%s)", s.addr, s.addr)
	return http.ListenAndServe(s.addr, mux)
}

// wsHandler returns an http.Handler for websocket connections (used in tests).
func (s *Server) wsHandler() http.Handler {
	return http.HandlerFunc(s.handleWS)
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("websocket upgrade error: %v", err)
		return
	}
	client := NewClient(s.hub, conn)
	s.hub.register <- client
	go client.WritePump()
	go client.ReadPump()
}
