package game

import (
	"log"
	"voidengine/internal/engine/core"
)

func SpawnWorldModels(arbiter *core.Arbiter) {
	hashtagMesh := []core.Vec3{}

	for y := -2.0; y <= 2.0; y += 0.5 {
		hashtagMesh = append(hashtagMesh, core.Vec3{X: -1, Y: y, Z: 0})
		hashtagMesh = append(hashtagMesh, core.Vec3{X: 1, Y: y, Z: 0})
	}

	for x := -2.0; x <= 2.0; x += 0.5 {
		hashtagMesh = append(hashtagMesh, core.Vec3{X: x, Y: -1, Z: 0})
		hashtagMesh = append(hashtagMesh, core.Vec3{X: x, Y: 1, Z: 0})
	}

	log.Printf("spawning hashtag (%d voxels) at (-4, 0, 10)\n", len(hashtagMesh))

	arbiter.ApplyDelta(core.StateDelta{
		Type: core.DeltaSpawnObject,
		Payload: core.WorldObject{
			ID:       "hashtag_gigante",
			Position: core.Vec3{X: -4, Y: 0, Z: 10},
			Metadata: map[string]any{"char": "#", "mesh": hashtagMesh},
		},
	})

	treeMesh := []core.Vec3{}

	for y := 0.0; y >= -2.0; y -= 0.5 {
		treeMesh = append(treeMesh, core.Vec3{X: 0, Y: y, Z: 0})
	}

	for x := -1.0; x <= 1.0; x += 0.5 {
		for z := -1.0; z <= 1.0; z += 0.5 {
			treeMesh = append(treeMesh, core.Vec3{X: x, Y: -2.5, Z: z})
		}
	}

	log.Printf("spawning tree (%d voxels) at (4, 0, 8)\n", len(treeMesh))

	arbiter.ApplyDelta(core.StateDelta{
		Type: core.DeltaSpawnObject,
		Payload: core.WorldObject{
			ID:       "arvore",
			Position: core.Vec3{X: 4, Y: 0, Z: 8},
			Metadata: map[string]any{"char": "*", "mesh": treeMesh},
		},
	})
}
