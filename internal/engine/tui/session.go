package tui

import (
	"voidengine/internal/engine/core"
	"voidengine/internal/network"
)

type PlayerSession struct {
	PlayerID   string
	CameraMode string
	CameraPos core.Vec3
	ZBuffer    [][]float64
	IsDirty    bool
	Conection  network.Session
	ActionChan chan core.Action
	NotifyChan chan struct{}
}
