package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"voidengine/internal/engine/core"
	"voidengine/internal/engine/tui"
	"voidengine/internal/game"

	"github.com/charmbracelet/ssh"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/bubbletea"
	"github.com/charmbracelet/wish/logging"
)

var playerLabelCounter uint64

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

func loadDotEnv(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		if key == "" {
			continue
		}

		if _, alreadySet := os.LookupEnv(key); !alreadySet {
			_ = os.Setenv(key, value)
		}
	}
}

func main() {
	loadDotEnv(".env")

	gameModule := &core.DummyModule{}
	if err := gameModule.Init(core.ModuleConfig{}); err != nil {
		log.Fatalln("Erro ao inicializar módulo de jogo:", err)
	}

	arbiter := core.NewArbiter(gameModule)

	arbiter.Start()

	core.StartLoop(gameModule, arbiter)

	// Spawna os modelos voxel do mundo
	game.SpawnWorldModels(arbiter)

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

				playerLabel := fmt.Sprintf("player%d", atomic.AddUint64(&playerLabelCounter, 1))

				log.Printf("Jogador conectado: %s (%s)\n", playerID, playerLabel)

				notifyChan := arbiter.Register(playerID)
				arbiter.ApplyDelta(core.StateDelta{
					Type:     core.DeltaSpawnPlayer,
					PlayerID: playerID,
					Payload: core.PlayerState{
						ID:       playerID,
						Position: core.Vec3{X: 0, Y: 0, Z: 0},
						Metadata: map[string]any{"label": playerLabel},
					},
				})

				netConn := &adapterSSH{session: s}
				playerSession := tui.NewPlayerSession(
					playerID,
					netConn,
					arbiter.ActionChan(),
					arbiter.Snapshot,
					func() {
						arbiter.ApplyDelta(core.StateDelta{
							Type:     core.DeltaRemovePlayer,
							PlayerID: playerID,
						})
						arbiter.Unregister(playerID)
					},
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
