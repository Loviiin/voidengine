package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"voidengine/internal/engine/core"
	"voidengine/internal/engine/tui"

	"github.com/charmbracelet/ssh"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/bubbletea"
	"github.com/charmbracelet/wish/logging"
)

type adapterSSH struct {
	session ssh.Session
}

func (a *adapterSSH) WindowSize() (int, int) {
	pty, _, _ := a.session.Pty()
	return pty.Window.Width, pty.Window.Height
}

func (a *adapterSSH) Read(p []byte) (int, error) {
	return a.session.Read(p)
}

func (a *adapterSSH) Write(p []byte) (int, error) {
	return a.session.Write(p)
}

func (a *adapterSSH) Close() error {
	return a.session.Close()
}

func main() {
	game := &core.DummyModule{}
	if err := game.Init(core.ModuleConfig{}); err != nil {
		log.Fatalln("Erro ao inicializar módulo de jogo:", err)
	}

	arbiter := core.NewArbiter(game)

	arbiter.Start()

	core.StartLoop(game, arbiter)

	arbiter.ApplyDelta(core.StateDelta{
		Type:    core.DeltaSpawnObject,
		Payload: core.WorldObject{ID: "obj1", Position: core.Vec3{X: 0, Y: 0, Z: 5}, Metadata: map[string]any{"char": "#"}},
	})
	arbiter.ApplyDelta(core.StateDelta{
		Type:    core.DeltaSpawnObject,
		Payload: core.WorldObject{ID: "obj2", Position: core.Vec3{X: -4, Y: 0, Z: 8}, Metadata: map[string]any{"char": "@"}},
	})
	arbiter.ApplyDelta(core.StateDelta{
		Type:    core.DeltaSpawnObject,
		Payload: core.WorldObject{ID: "obj3", Position: core.Vec3{X: 4, Y: 0, Z: 8}, Metadata: map[string]any{"char": "&"}},
	})

	host := "localhost"
	port := 2222

	s, err := wish.NewServer(
		wish.WithAddress(fmt.Sprintf("%s:%d", host, port)),
		wish.WithHostKeyPath(".ssh/term_info_ed25519"),
		wish.WithMiddleware(
			bubbletea.Middleware(func(s ssh.Session) (tea.Model, []tea.ProgramOption) {
				_, _, active := s.Pty()
				if !active {
					log.Println("Conexão sem PTY recusada")
					return nil, nil
				}

				playerID := s.User()
				if playerID == "" {
					playerID = "guest_" + fmt.Sprint(time.Now().Unix())
				}

				notifyChan := arbiter.Register(playerID)

				netConn := &adapterSSH{session: s}
				playerSession := tui.NewPlayerSession(
					playerID,
					netConn,
					arbiter.ActionChan(),
					arbiter.Snapshot,
					func() { arbiter.Unregister(playerID) },
				)
				playerSession.NotifyChan = notifyChan

				return playerSession, []tea.ProgramOption{tea.WithAltScreen()}
			}),
			logging.Middleware(),
		),
	)
	if err != nil {
		log.Fatalln("Erro ao iniciar o servidor Wish:", err)
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	log.Printf("VoidEngine rodando! Conecte usando: ssh -p %d %s\n", port, host)

	go func() {
		if err := s.ListenAndServe(); err != nil {
			log.Println("Servidor SSH encerrado:", err)
		}
	}()

	<-done
	log.Println("\nDesligando a VoidEngine...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.Shutdown(ctx); err != nil {
		log.Fatalln(err)
	}
}
