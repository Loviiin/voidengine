package tui

import (
	"voidengine/internal/engine/core"
	"voidengine/internal/engine/render"
	"voidengine/internal/network"
)

type PlayerSession struct {
	PlayerID    string
	Camera      *render.Camera
	ZBuffer     [][]float64
	Screen      [][]rune
	Connection  network.Session
	ActionChan  chan core.Action
	NotifyChan  chan struct{}
	getSnapshot func() core.GameSnapshot
	onClose     func()
}

func NewPlayerSession(id string, conn network.Session, actionChan chan core.Action, getSnapshot func() core.GameSnapshot, onClose func()) *PlayerSession {
	width, height := conn.WindowSize()

	zbuf := make([][]float64, height)
	screen := make([][]rune, height)
	for i := 0; i < height; i++ {
		zbuf[i] = make([]float64, width)
		screen[i] = make([]rune, width)
	}

	notify := make(chan struct{}, 10)

	return &PlayerSession{
		PlayerID:    id,
		Camera:      &render.Camera{Position: core.Vec3{X: 0, Y: 0, Z: -10}, Mode: render.CameraModeOrbital},
		ZBuffer:     zbuf,
		Screen:      screen,
		Connection:  conn,
		ActionChan:  actionChan,
		NotifyChan:  notify,
		getSnapshot: getSnapshot,
		onClose:     onClose,
	}
}
