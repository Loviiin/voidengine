package tui

import (
	"fmt"
	"strings"

	"voidengine/internal/engine/core"
	"voidengine/internal/engine/render"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type notifyMsg struct{}

// waitForNotification converte a leitura bloqueante do canal em um comando assíncrono para o Bubbletea
func waitForNotification(sub chan struct{}) tea.Cmd {
	return func() tea.Msg {
		<-sub
		return notifyMsg{}
	}
}

// Init é chamado pelo Bubbletea quando a sessão inicia
func (s *PlayerSession) Init() tea.Cmd {
	return waitForNotification(s.NotifyChan)
}

// Update processa os eventos do terminal e os sinais do motor de jogo
func (s *PlayerSession) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		s.ZBuffer = make([][]float64, msg.Height)
		s.Screen = make([][]rune, msg.Height)
		for i := range s.ZBuffer {
			s.ZBuffer[i] = make([]float64, msg.Width)
			s.Screen[i] = make([]rune, msg.Width)
		}
		return s, nil

	case notifyMsg:
		return s, waitForNotification(s.NotifyChan)

	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC || msg.Type == tea.KeyEsc {
			if s.onClose != nil {
				s.onClose()
			}
			return s, tea.Quit
		}
		HandleInput(s, msg)
		return s, nil
	}

	return s, nil
}

// View é chamado sempre que o Bubbletea determina que a tela precisa ser desenhada
func (s *PlayerSession) View() string {
	if len(s.ZBuffer) == 0 || len(s.Screen) == 0 {
		return "Inicializando VoidEngine..."
	}

	width := len(s.ZBuffer[0])
	height := len(s.ZBuffer)

	snap := s.getSnapshot()
	if s.Camera.Mode == render.CameraModeFirstPerson {
		if player, ok := snap.Players[s.PlayerID]; ok {
			s.Camera.Position = player.Position
		}
	}

	frame := s.Camera.RenderFrame(snap, s.PlayerID, width, height, s.ZBuffer, s.Screen)
	if !core.IsDebugEnabled() {
		return frame
	}

	metrics := core.GetLoopMetrics()
	metricsText := fmt.Sprintf("FPS: %.0f | Ticks: %.0f", metrics.FPS, metrics.TickRate)

	lines := strings.Split(frame, "\n")
	if len(lines) > 0 && len(lines[0]) > 0 {
		overlayStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("10")).
			Bold(true)

		styledMetrics := overlayStyle.Render(metricsText)

		firstLine := lines[0]
		if len(firstLine) > len(metricsText) {
			endPos := len(firstLine) - len(metricsText)
			if endPos > 0 {
				lines[0] = firstLine[:endPos] + styledMetrics
			} else {
				lines[0] = styledMetrics
			}
		} else {
			lines[0] = styledMetrics
		}

		frame = strings.Join(lines, "\n")
	}

	return frame
}
