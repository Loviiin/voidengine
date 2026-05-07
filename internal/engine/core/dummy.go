package core

import "fmt"

type DummyModule struct {
	initialized bool
}

func (d *DummyModule) Init(cfg ModuleConfig) error {
	d.initialized = true
	fmt.Println("[DummyModule] Init chamado. Módulo pronto.")
	return nil
}

func (d *DummyModule) Tick(state GameSnapshot) []StateDelta {
	return nil
}

func (d *DummyModule) HandleAction(action Action) ([]StateDelta, error) {
	fmt.Printf("[DummyModule] Ação recebida: player=%s type=%s\n", action.PlayerID, action.Type)
	return nil, nil
}

func (d *DummyModule) Requires3D() bool {
	return true
}

func (d *DummyModule) RequiresPhysicsTick() bool {
	return false
}

func (d *DummyModule) RenderOverlay(playerID string, state GameSnapshot) string {
	return fmt.Sprintf("[DummyModule] Overlay para %s | Tick: %d", playerID, state.Tick)
}

func (d *DummyModule) Shutdown() error {
	fmt.Println("[DummyModule] Shutdown chamado.")
	return nil
}
