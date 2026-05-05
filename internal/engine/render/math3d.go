package render

import (
	"voidengine/internal/engine/core"
)

const (
	fontCorrection = 2.0

	// scaleX e scaleY definem o "zoom" ou Campo de Visão (FOV) da câmera.
	// Valores entre 30.0 e 50.0 costumam funcionar bem para terminais.
	scaleX = 40.0
	scaleY = 40.0
)

// ProjectToScreen converte um ponto 3D no espaço para as coordenadas 2D do terminal.
func ProjectToScreen(pos core.Vec3, screenWidth, screenHeight int) (u, v int, z float64, visible bool) {
	if pos.Z <= 0.1 {
		return 0, 0, pos.Z, false
	}

	centerX := float64(screenWidth) / 2.0
	centerY := float64(screenHeight) / 2.0

	projU := (pos.X/pos.Z)*scaleX*fontCorrection + centerX
	projV := (pos.Y/pos.Z)*scaleY + centerY


	u = int(projU)
	v = int(projV)
	z = pos.Z

	if u >= 0 && u < screenWidth && v >= 0 && v < screenHeight {
		return u, v, z, true
	}

	return u, v, z, false
}
