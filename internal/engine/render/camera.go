package render

import (
	"voidengine/internal/engine/core"
)

// CameraMode defines how the camera behaves (e.g., orbital, first-person).
type CameraMode int

const (
	CameraModeOrbital CameraMode = iota
	CameraModeFirstPerson
)

type Camera struct {
	Position core.Vec3
	Mode     CameraMode
}

func (cam *Camera) RenderFrame(snap core.GameSnapshot, localPlayerID string, width, height int, zbuf [][]float64, screen [][]rune) string {
	Clear(zbuf, screen)

	// Desenhar Objetos do Mundo
	for _, o := range snap.Objects {
		rel := core.Vec3{
			X: o.Position.X - cam.Position.X,
			Y: o.Position.Y - cam.Position.Y,
			Z: o.Position.Z - cam.Position.Z,
		}

		u, v, z, visible := ProjectToScreen(rel, width, height)
		if !visible {
			continue
		}

		// Tenta extrair um char do metadata, senão usa '#'
		char := '#'
		if m, ok := o.Metadata["char"]; ok {
			if s, sok := m.(string); sok && len(s) > 0 {
				char = []rune(s)[0]
			}
		}

		Draw(zbuf, screen, u, v, z, char)
	}

	// Desenhar Outros Jogadores
	for _, p := range snap.Players {
		if p.ID == localPlayerID {
			continue
		}

		rel := core.Vec3{
			X: p.Position.X - cam.Position.X,
			Y: p.Position.Y - cam.Position.Y,
			Z: p.Position.Z - cam.Position.Z,
		}

		u, v, z, visible := ProjectToScreen(rel, width, height)
		if !visible {
			continue
		}

		Draw(zbuf, screen, u, v, z, '@')
	}

	return RenderToString(screen)
}
