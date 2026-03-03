package engine

import (
	"context"
	"encoding/binary"
	"math"
)

// SineWave fills a buffer with sine wave samples via WASM.
func (e *Engine) SineWave(count int, time, freq, amplitude float32) []float32 {
	ctx := context.Background()
	mem := e.modWaves.Memory()

	// Allocate output in WASM memory (reuse beginning of linear memory)
	outOffset := uint32(0)
	buf := make([]float32, count)

	fn := e.modWaves.ExportedFunction("sine_wave")
	if fn == nil {
		return buf
	}

	_, _ = fn.Call(ctx,
		uint64(outOffset),
		uint64(count),
		uint64(math.Float32bits(time)),
		uint64(math.Float32bits(freq)),
		uint64(math.Float32bits(amplitude)),
	)

	// Read results from WASM memory
	for i := 0; i < count; i++ {
		offset := outOffset + uint32(i*4)
		b, ok := mem.Read(offset, 4)
		if !ok {
			break
		}
		buf[i] = math.Float32frombits(binary.LittleEndian.Uint32(b))
	}

	return buf
}

// NoiseWave fills a buffer with noise samples via WASM.
func (e *Engine) NoiseWave(count int, time, scale float32) []float32 {
	ctx := context.Background()
	mem := e.modWaves.Memory()

	outOffset := uint32(0)
	buf := make([]float32, count)

	fn := e.modWaves.ExportedFunction("noise_wave")
	if fn == nil {
		return buf
	}

	_, _ = fn.Call(ctx,
		uint64(outOffset),
		uint64(count),
		uint64(math.Float32bits(time)),
		uint64(math.Float32bits(scale)),
	)

	for i := 0; i < count; i++ {
		offset := outOffset + uint32(i*4)
		b, ok := mem.Read(offset, 4)
		if !ok {
			break
		}
		buf[i] = math.Float32frombits(binary.LittleEndian.Uint32(b))
	}

	return buf
}
