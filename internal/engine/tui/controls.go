package tui

import (
	"math"

	"voidengine/internal/engine/core"
	"voidengine/internal/engine/render"

	tea "github.com/charmbracelet/bubbletea"
)

const yawTurnStep = 0.10
const moveStep = 0.5

func moveForward(cam *render.Camera, step float64) {
	cam.Position.X += math.Sin(cam.Yaw) * step
	cam.Position.Z += math.Cos(cam.Yaw) * step
}

func moveRight(cam *render.Camera, step float64) {
	cam.Position.X += math.Cos(cam.Yaw) * step
	cam.Position.Z -= math.Sin(cam.Yaw) * step
}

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
		moveForward(s.Camera, moveStep)
		return
	case "s", "down":
		moveForward(s.Camera, -moveStep)
		return
	case "a", "left":
		moveRight(s.Camera, -moveStep)
		return
	case "d", "right":
		moveRight(s.Camera, moveStep)
		return
	case "q":
		s.Camera.Yaw -= yawTurnStep
		return
	case "e":
		s.Camera.Yaw += yawTurnStep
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
