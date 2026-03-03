package engine

import (
	"context"
	"encoding/binary"
	"math"
)

// Particle represents a 2D particle with position and velocity.
type Particle struct {
	X, Y, VX, VY float32
}

// ParticlesUpdate updates particles via WASM physics.
func (e *Engine) ParticlesUpdate(particles []Particle, dt, gravity, w, h float32) {
	ctx := context.Background()
	mem := e.modParticles.Memory()

	fn := e.modParticles.ExportedFunction("particles_update")
	if fn == nil || len(particles) == 0 {
		return
	}

	count := len(particles)
	offset := uint32(0)

	// Write particles to WASM memory
	buf := make([]byte, count*16) // 4 floats * 4 bytes each
	for i, p := range particles {
		base := i * 16
		binary.LittleEndian.PutUint32(buf[base:], math.Float32bits(p.X))
		binary.LittleEndian.PutUint32(buf[base+4:], math.Float32bits(p.Y))
		binary.LittleEndian.PutUint32(buf[base+8:], math.Float32bits(p.VX))
		binary.LittleEndian.PutUint32(buf[base+12:], math.Float32bits(p.VY))
	}
	mem.Write(offset, buf)

	_, _ = fn.Call(ctx,
		uint64(offset),
		uint64(count),
		uint64(math.Float32bits(dt)),
		uint64(math.Float32bits(gravity)),
		uint64(math.Float32bits(w)),
		uint64(math.Float32bits(h)),
	)

	// Read back updated particles
	data, ok := mem.Read(offset, uint32(count*16))
	if !ok {
		return
	}
	for i := range particles {
		base := i * 16
		particles[i].X = math.Float32frombits(binary.LittleEndian.Uint32(data[base:]))
		particles[i].Y = math.Float32frombits(binary.LittleEndian.Uint32(data[base+4:]))
		particles[i].VX = math.Float32frombits(binary.LittleEndian.Uint32(data[base+8:]))
		particles[i].VY = math.Float32frombits(binary.LittleEndian.Uint32(data[base+12:]))
	}
}
