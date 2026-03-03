package engine

import (
	"context"
	"encoding/binary"
	"math"
)

// MorphCompute computes per-character morph between two strings.
// step: 0.0 = fully source, 1.0 = fully destination.
func (e *Engine) MorphCompute(src, dst string, step float32) []rune {
	ctx := context.Background()
	mem := e.modMorph.Memory()

	fn := e.modMorph.ExportedFunction("morph_compute")
	if fn == nil {
		return nil
	}

	srcBytes := []byte(src)
	dstBytes := []byte(dst)

	// Write source string to WASM memory
	srcOffset := uint32(0)
	mem.Write(srcOffset, srcBytes)

	// Write dest string after source
	dstOffset := srcOffset + uint32(len(srcBytes))
	mem.Write(dstOffset, dstBytes)

	// Output after both strings
	maxLen := len(srcBytes)
	if len(dstBytes) > maxLen {
		maxLen = len(dstBytes)
	}
	outOffset := dstOffset + uint32(len(dstBytes))

	results, _ := fn.Call(ctx,
		uint64(srcOffset),
		uint64(len(srcBytes)),
		uint64(dstOffset),
		uint64(len(dstBytes)),
		uint64(math.Float32bits(step)),
		uint64(outOffset),
	)

	if len(results) == 0 {
		return nil
	}

	count := int(results[0])
	if count > maxLen {
		count = maxLen
	}

	runes := make([]rune, count)
	for i := 0; i < count; i++ {
		offset := outOffset + uint32(i*4)
		b, ok := mem.Read(offset, 4)
		if !ok {
			break
		}
		runes[i] = rune(binary.LittleEndian.Uint32(b))
	}

	return runes
}
