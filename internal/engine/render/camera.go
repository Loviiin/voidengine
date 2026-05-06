package render

import (
	"voidengine/internal/engine/core"
)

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

	for _, o := range snap.Objects {
		char := '#'
		if m, ok := o.Metadata["char"]; ok {
			if s, sok := m.(string); sok && len(s) > 0 {
				char = []rune(s)[0]
			}
		}

		var voxels []core.Vec3
		if mesh, ok := o.Metadata["mesh"]; ok {
			if v, vok := mesh.([]core.Vec3); vok {
				voxels = v
			}
		}

		if len(voxels) == 0 {
			voxels = []core.Vec3{{X: 0, Y: 0, Z: 0}}
		}

		baseSize := 1.0
		for _, vLocal := range voxels {
			voxelPos := core.Vec3{
				X: o.Position.X + vLocal.X,
				Y: o.Position.Y + vLocal.Y,
				Z: o.Position.Z + vLocal.Z,
			}

			rel := core.Vec3{
				X: voxelPos.X - cam.Position.X,
				Y: voxelPos.Y - cam.Position.Y,
				Z: voxelPos.Z - cam.Position.Z,
			}

			u, v, z, _ := ProjectToScreen(rel, width, height)
			if z <= 0.1 {
				continue
			}

			boxWidth := int((baseSize / rel.Z) * scaleX * fontCorrection)
			boxHeight := int((baseSize / rel.Z) * scaleY)

			if boxWidth < 1 {
				boxWidth = 1
			}
			if boxHeight < 1 {
				boxHeight = 1
			}

			halfW := boxWidth / 2
			halfH := boxHeight / 2

			for dy := -halfH; dy <= halfH; dy++ {
				for dx := -halfW; dx <= halfW; dx++ {
					Draw(zbuf, screen, u+dx, v+dy, z, char)
				}
			}
		}
	}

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
