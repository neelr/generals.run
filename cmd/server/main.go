package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	bm "github.com/charmbracelet/wish/bubbletea"
	"github.com/muesli/termenv"

	"github.com/charmbracelet/lipgloss"

	"generals.run/internal/server"
	"generals.run/internal/tui"
)

func main() {
	// Force ANSI256 on the default lipgloss renderer so SSH sessions get color.
	// The server's stdout is not a TTY, so auto-detection falls back to no color.
	// We use ANSI256 instead of TrueColor for compatibility with macOS Terminal.app.
	lipgloss.SetColorProfile(termenv.ANSI256)

	addr := flag.String("addr", ":8080", "HTTP/WS server address")
	sshAddr := flag.String("ssh", ":2222", "SSH server address")
	webDir := flag.String("web", "web", "path to web/ directory")
	keyPath := flag.String("host-key", ".ssh/generals_run_host_key", "SSH host key path")
	flag.Parse()

	// Start HTTP/WS server.
	httpSrv := server.NewServer(*addr, *webDir)
	go func() {
		if err := httpSrv.Run(); err != nil {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	// Ensure host key directory exists.
	os.MkdirAll(".ssh", 0700)

	// Start SSH server.
	wsAddr := "localhost" + *addr
	sshSrv, err := wish.NewServer(
		wish.WithAddress(*sshAddr),
		wish.WithHostKeyPath(*keyPath),
		wish.WithMiddleware(
			bm.MiddlewareWithColorProfile(func(sess ssh.Session) (tea.Model, []tea.ProgramOption) {
				user := sess.User()
				if user == "" {
					user = "player"
				}
				app := tui.NewAppWithContext(wsAddr, user, sess.Context())
				return app, []tea.ProgramOption{
					tea.WithAltScreen(),
					tea.WithMouseCellMotion(),
				}
			}, termenv.ANSI256),
		),
	)
	if err != nil {
		log.Fatalf("SSH server error: %v", err)
	}

	log.Printf("SSH server listening on %s (ssh <name>@localhost%s)", *sshAddr, *sshAddr)

	// Handle shutdown signals.
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := sshSrv.ListenAndServe(); err != nil {
			log.Fatalf("SSH server error: %v", err)
		}
	}()

	<-done
	log.Println("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	sshSrv.Shutdown(ctx)
}
