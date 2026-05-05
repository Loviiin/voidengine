package tui

import (
	tea "github.com/charmbracelet/bubbletea"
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

		// TODO: Passar os inputs para o controls.go tratar as intenções de movimento (WASD/Tab)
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

	return s.Camera.RenderFrame(snap, s.PlayerID, width, height, s.ZBuffer, s.Screen)
}
