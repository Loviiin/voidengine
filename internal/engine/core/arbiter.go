package core

import (
	"sync"
	"maps"
)

type Arbiter struct{
	sessionNotify map[string]chan struct{}

	muSessoes sync.RWMutex

	players map[string]PlayerState
	objects []WorldObject
	tick    uint64
	muEstado sync.RWMutex

	activeModule GameModule
	actionChan   chan Action
}

func (a *Arbiter) applyDelta(delta StateDelta) {
	switch delta.Type {
	case DeltaMovePlayer:
		if p, ok := a.players[delta.PlayerID]; ok {
			if pos, ok := delta.Payload.(Vec3); ok {
				p.Position = pos
				a.players[delta.PlayerID] = p
			}
		}
	case DeltaSpawnObject:
		if obj, ok := delta.Payload.(WorldObject); ok {
			a.objects = append(a.objects, obj)
		}
	case DeltaRemoveObject:
		if id, ok := delta.Payload.(string); ok {
			for i, obj := range a.objects {
				if obj.ID == id {
					a.objects = append(a.objects[:i], a.objects[i+1:]...)
					break
				}
			}
		}
	case DeltaUpdateMeta:
		if p, ok := a.players[delta.PlayerID]; ok {
			if meta, ok := delta.Payload.(map[string]any); ok {
				if p.Metadata == nil {
					p.Metadata = make(map[string]any)
				}
				for k, v := range meta {
					p.Metadata[k] = v
				}
				a.players[delta.PlayerID] = p
			}
		}
	}
}

func (a *Arbiter) ApplyDelta(delta StateDelta) {
	a.muEstado.Lock()
	defer a.muEstado.Unlock()

	a.applyDelta(delta)
}

func (a *Arbiter) Register(playerID string) {
	a.muSessoes.Lock()
	defer a.muSessoes.Unlock()

	a.sessionNotify[playerID] = make(chan struct{})
}

func (a *Arbiter) Unregister(playerID string) {
	a.muSessoes.Lock()
	defer a.muSessoes.Unlock()

	ch, ok := a.sessionNotify[playerID]
	if !ok {
		return
	}

	close(ch)
	delete(a.sessionNotify, playerID)
}

func NewArbiter(module GameModule) *Arbiter {
	return &Arbiter{
		sessionNotify: make(map[string]chan struct{}),
		players: make(map[string]PlayerState),
		objects: []WorldObject{},
		activeModule: module,
		actionChan: make(chan Action),
	}
}

func (a *Arbiter) Snapshot() GameSnapshot {
	a.muEstado.RLock()
	defer a.muEstado.RUnlock()

	playersCopy := maps.Clone(a.players)
	objectsCopy := append([]WorldObject{}, a.objects...)

	return GameSnapshot{
		Players: playersCopy,
		Objects: objectsCopy,
		Tick:    a.tick,
	}
}

func (a *Arbiter) Start() {
    go func() {
        for action := range a.actionChan {
            deltas, err := a.activeModule.HandleAction(action)
            if err != nil {
                continue
            }

            a.muEstado.Lock()
            for _, delta := range deltas {
                switch delta.Type {
                case DeltaMovePlayer:
                    if p, ok := a.players[delta.PlayerID]; ok {
                        if pos, ok := delta.Payload.(Vec3); ok {
                            p.Position = pos
                            a.players[delta.PlayerID] = p
                        }
                    }
                case DeltaSpawnObject:
                    if obj, ok := delta.Payload.(WorldObject); ok {
                        a.objects = append(a.objects, obj)
                    }
                case DeltaRemoveObject:
                    if id, ok := delta.Payload.(string); ok {
                        for i, obj := range a.objects {
                            if obj.ID == id {
                                a.objects = append(a.objects[:i], a.objects[i+1:]...)
                                break
                            }
                        }
                    }
                case DeltaUpdateMeta:
                    if p, ok := a.players[delta.PlayerID]; ok {
                        if meta, ok := delta.Payload.(map[string]any); ok {
                            for k, v := range meta {
                                p.Metadata[k] = v
                            }
                            a.players[delta.PlayerID] = p
                        }
                    }
                }
            }
            a.tick++
            a.muEstado.Unlock()

            a.muSessoes.RLock()
            for _, ch := range a.sessionNotify {
                select {
                case ch <- struct{}{}:
                default:
                }
            }
            a.muSessoes.RUnlock()
        }
    }()
}
