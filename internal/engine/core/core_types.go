package core

type PlayerState struct {
	ID       string
	Position Vec3
	Metadata map[string]any
}

type Vec3 struct {
	X, Y, Z float64
}

type WorldObject struct {
	ID       string
	Type     string
	Position Vec3
	Metadata map[string]any
}

type GameSnapshot struct {
	Players map[string]PlayerState
	Objects []WorldObject
	Tick    uint64
}

type DeltaType string

const (
	DeltaMovePlayer   DeltaType = "move_player"
	DeltaSpawnObject  DeltaType = "spawn_object"
	DeltaRemoveObject DeltaType = "remove_object"
	DeltaUpdateMeta   DeltaType = "update_meta"
)

// StateDelta é a única forma de um módulo MODIFICAR o estado global.
type StateDelta struct {
	Type     DeltaType
	PlayerID string // jogador afetado
	Payload  any
}

// Action é uma intenção de um jogador enviada ao árbitro.
// O árbitro passa para o módulo de jogo, que decide se é válida.
type Action struct {
	PlayerID string
	Type     string
	Payload  map[string]any
}

// ModuleConfig carrega as configurações iniciais para um módulo de jogo.
// Cada módulo define o que precisa ler daqui.
type ModuleConfig struct {
	Settings map[string]any
}