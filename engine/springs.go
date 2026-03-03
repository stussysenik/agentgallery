package engine

import (
	"context"
	"math"
)

// SpringUpdate solves one step of a damped harmonic oscillator via WASM.
// Returns (new position, new velocity).
func (e *Engine) SpringUpdate(pos, vel, target, dt, freq, damping float32) (float32, float32) {
	ctx := context.Background()

	fn := e.modSprings.ExportedFunction("spring_update")
	if fn == nil {
		return pos, vel
	}

	results, _ := fn.Call(ctx,
		uint64(math.Float32bits(pos)),
		uint64(math.Float32bits(vel)),
		uint64(math.Float32bits(target)),
		uint64(math.Float32bits(dt)),
		uint64(math.Float32bits(freq)),
		uint64(math.Float32bits(damping)),
	)

	if len(results) == 0 {
		return pos, vel
	}

	packed := results[0]
	newPos := math.Float32frombits(uint32(packed >> 32))
	newVel := math.Float32frombits(uint32(packed & 0xFFFFFFFF))
	return newPos, newVel
}
