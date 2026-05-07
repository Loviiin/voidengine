package core

import (
	"log"
	"sync"
	"sync/atomic"
	"time"
)

// LoopMetrics armazena métricas de performance da game loop
type LoopMetrics struct {
	FPS        float64
	TickRate   float64
	TotalTicks int64
}

var (
	currentMetrics LoopMetrics
	metricsMutex   sync.RWMutex

	frameCounter   int64
	tickCounter    int64
	lastUpdateTime = time.Now()
)

// GetLoopMetrics retorna as métricas atuais da game loop
func GetLoopMetrics() LoopMetrics {
	metricsMutex.RLock()
	defer metricsMutex.RUnlock()
	return currentMetrics
}

// updateMetrics calcula e atualiza as métricas
func updateMetrics() {
	now := time.Now()
	elapsed := now.Sub(lastUpdateTime).Seconds()

	if elapsed > 0 {
		frames := atomic.LoadInt64(&frameCounter)
		ticks := atomic.LoadInt64(&tickCounter)

		fps := float64(frames) / elapsed
		tickRate := float64(ticks) / elapsed

		// Atualiza métricas
		metricsMutex.Lock()
		currentMetrics.FPS = fps
		currentMetrics.TickRate = tickRate
		currentMetrics.TotalTicks = ticks
		metricsMutex.Unlock()

		// Reset para próximo intervalo
		atomic.StoreInt64(&frameCounter, 0)
		atomic.StoreInt64(&tickCounter, 0)
		lastUpdateTime = now

		if IsDebugEnabled() {
			log.Printf("[LOOP DEBUG] FPS: %.2f | TickRate: %.2f ticks/s | Total: %d\n", fps, tickRate, ticks)
		}
	}
}

// StartLoop inicia o loop de física da engine, se o módulo exigir.
func StartLoop(module GameModule, arbiter *Arbiter) {

	if !module.Requires3D() {
		return
	}
	ticker := time.NewTicker(8 * time.Millisecond)
	debugTicker := time.NewTicker(100 * time.Millisecond)

	go func() {
		defer ticker.Stop()
		defer debugTicker.Stop()

		for {
			select {
			case <-ticker.C:
				snapshot := arbiter.Snapshot()

				deltas := module.Tick(snapshot)

				for _, delta := range deltas {
					arbiter.ApplyDelta(delta)
				}

				atomic.AddInt64(&frameCounter, 1)
				atomic.AddInt64(&tickCounter, 1)

			case <-debugTicker.C:
				updateMetrics()
			}
		}
	}()
}
