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

func movePlayerInWorld(s *PlayerSession, forwardStep, rightStep float64) {
	snap := s.getSnapshot()
	current, ok := snap.Players[s.PlayerID]
	if !ok {
		return
	}

	forwardX := math.Sin(s.Camera.Yaw)
	forwardZ := math.Cos(s.Camera.Yaw)
	rightX := math.Cos(s.Camera.Yaw)
	rightZ := -math.Sin(s.Camera.Yaw)

	newPos := core.Vec3{
		X: current.Position.X + forwardX*forwardStep + rightX*rightStep,
		Y: current.Position.Y,
		Z: current.Position.Z + forwardZ*forwardStep + rightZ*rightStep,
	}

	sendAction(s, "move", newPos)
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
		if s.Camera.Mode == render.CameraModeOrbital {
			moveForward(s.Camera, moveStep)
			return
		}
		movePlayerInWorld(s, moveStep, 0)
		return
	case "s", "down":
		if s.Camera.Mode == render.CameraModeOrbital {
			moveForward(s.Camera, -moveStep)
			return
		}
		movePlayerInWorld(s, -moveStep, 0)
		return
	case "a", "left":
		if s.Camera.Mode == render.CameraModeOrbital {
			moveRight(s.Camera, -moveStep)
			return
		}
		movePlayerInWorld(s, 0, -moveStep)
		return
	case "d", "right":
		if s.Camera.Mode == render.CameraModeOrbital {
			moveRight(s.Camera, moveStep)
			return
		}
		movePlayerInWorld(s, 0, moveStep)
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
