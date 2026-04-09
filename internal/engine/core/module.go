package core


type GameModule interface {
	Init(cfg ModuleConfig) error

	Tick(state GameSnapshot) []StateDelta

	HandleAction(action Action) ([]StateDelta, error)

	Requires3D() bool

	RequiresPhysicsTick() bool

	RenderOverlay(playerID string, state GameSnapshot) string

	Shutdown() error
}