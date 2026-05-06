package tui

import (
	"voidengine/internal/engine/core"
	"voidengine/internal/engine/render"

	tea "github.com/charmbracelet/bubbletea"
)

// HandleInput traduz eventos de teclado em mudanças de estado local ou ações globais.
func HandleInput(s *PlayerSession, msg tea.KeyMsg) {
	switch msg.String() {
	case "tab":
		if s.Camera.Mode == render.CameraModeOrbital {
			s.Camera.Mode = render.CameraModeFirstPerson
		} else {
			s.Camera.Mode = render.CameraModeOrbital
		}
		return
	case "w", "up":
		s.Camera.Position.Z += 0.5
		return
	case "s", "down":
		s.Camera.Position.Z -= 0.5
		return
	case "a", "left":
		s.Camera.Position.X -= 0.5
		return
	case "d", "right":
		s.Camera.Position.X += 0.5
		return
	}
}

// sendAction empacota a intenção e a envia ao Árbitro de forma segura.
func sendAction(s *PlayerSession, actionType string, payload any) {
	var payloadMap map[string]any
	switch v := payload.(type) {
	case map[string]any:
		payloadMap = v
	case core.Vec3:
		payloadMap = map[string]any{"x": v.X, "y": v.Y, "z": v.Z}
	default:
		payloadMap = map[string]any{"value": v}
	}

	action := core.Action{
		PlayerID: s.PlayerID,
		Type:     actionType,
		Payload:  payloadMap,
	}
	select {
	case s.ActionChan <- action:
	default:
	}
}
