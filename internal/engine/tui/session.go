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
	Connection  network.Session
	ActionChan chan core.Action
	NotifyChan chan struct{}
}

func NewPlayerSession(id string, conn network.Session) *PlayerSession {
	width, height := conn.WindowSize()
	buffer := make([][]float64, height)
	for i := range buffer {
		buffer[i] = make([]float64, width)
	}
	action := make(chan core.Action, 10)
	notify := make(chan struct{}, 10)
	return &PlayerSession{
		PlayerID:   id,
		CameraMode: "default",
		CameraPos:  core.Vec3{X: 0, Y: 0, Z: 0},
		ZBuffer:    buffer,
		IsDirty:    false,
		Connection:  conn,
		ActionChan: action,
		NotifyChan: notify,
	}
}
