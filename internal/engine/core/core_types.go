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
	DeltaSpawnPlayer  DeltaType = "spawn_player"
	DeltaRemovePlayer DeltaType = "remove_player"
	DeltaSpawnObject  DeltaType = "spawn_object"
	DeltaRemoveObject DeltaType = "remove_object"
	DeltaUpdateMeta   DeltaType = "update_meta"
)

type StateDelta struct {
	Type     DeltaType
	PlayerID string
	Payload  any
}

type Action struct {
	PlayerID string
	Type     string
	Payload  map[string]any
}

type ModuleConfig struct {
	Settings map[string]any
}
