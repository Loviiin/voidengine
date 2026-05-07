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
	if action.Type != "move" {
		return nil, nil
	}

	x, xOK := action.Payload["x"].(float64)
	y, yOK := action.Payload["y"].(float64)
	z, zOK := action.Payload["z"].(float64)
	if !xOK || !yOK || !zOK {
		return nil, fmt.Errorf("payload inválido para move: %v", action.Payload)
	}

	return []StateDelta{{
		Type:     DeltaMovePlayer,
		PlayerID: action.PlayerID,
		Payload:  Vec3{X: x, Y: y, Z: z},
	}}, nil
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
