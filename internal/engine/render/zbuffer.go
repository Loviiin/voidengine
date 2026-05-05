package render

import (
	"math"
	"strings"
)

// Clear limpa o Z-Buffer e a matriz de tela para preparar o próximo frame.
// Preenche o Z-Buffer com "infinito" e a tela com espaços em branco.
func Clear(zbuffer [][]float64, screen [][]rune) {
	for y := range zbuffer {
		for x := range zbuffer[y] {
			zbuffer[y][x] = math.MaxFloat64
			screen[y][x] = ' '
		}
	}
}

// Draw escreve um caractere na tela se ele estiver mais próximo da câmera do que o que já está lá
func Draw(zbuffer [][]float64, screen [][]rune, u, v int, z float64, char rune) {

	if v < 0 || v >= len(zbuffer) || u < 0 || u >= len(zbuffer[0]) {
		return
	}

	// 2. O Teste de Profundidade (Z-Test)
	// Se o 'z' deste pixel for menor que o guardado, ele está na frente
	if z < zbuffer[v][u] {
		zbuffer[v][u] = z
		screen[v][u] = char
	}
}

// RenderToString converte a matriz bidimensional de runas em uma única string
func RenderToString(screen [][]rune) string {
	var builder strings.Builder

	for y := 0; y < len(screen); y++ {
		builder.WriteString(string(screen[y]))

		if y < len(screen)-1 {
			builder.WriteRune('\n')
		}
	}

	return builder.String()
}
