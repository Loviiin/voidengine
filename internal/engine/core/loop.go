package core

import "time"

// StartLoop inicia o loop de física da engine, se o módulo exigir.
func StartLoop(module GameModule, arbiter *Arbiter) {
	
	if !module.Requires3D() {
		return
	}
	//TODO: Verificar se é possível aumentar o tickrate dependendo do desempenho
	ticker := time.NewTicker(16 * time.Millisecond)
	go func() {
		for range ticker.C {
			snapshot := arbiter.Snapshot()

			deltas := module.Tick(snapshot)

			for _, delta := range deltas {
				arbiter.ApplyDelta(delta)
			}
		}
	}()
}
