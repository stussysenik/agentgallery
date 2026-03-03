package engine

import (
	"context"
	"encoding/binary"
)

// BrailleEncode converts 8 dot positions into a braille unicode rune.
func (e *Engine) BrailleEncode(dots uint8) rune {
	ctx := context.Background()

	fn := e.modBraille.ExportedFunction("braille_encode")
	if fn == nil {
		return '?'
	}

	results, _ := fn.Call(ctx, uint64(dots))
	if len(results) == 0 {
		return '?'
	}

	return rune(results[0])
}

// BrailleRender converts a pixel buffer into braille characters via WASM.
func (e *Engine) BrailleRender(pixels []byte, width, height int) []rune {
	ctx := context.Background()
	mem := e.modBraille.Memory()

	fn := e.modBraille.ExportedFunction("braille_render")
	if fn == nil {
		return nil
	}

	// Write pixel data to WASM memory
	pixelOffset := uint32(0)
	if !mem.Write(pixelOffset, pixels) {
		return nil
	}

	// Output starts after pixel data
	cols := width / 2
	rows := height / 4
	outCount := cols * rows
	outOffset := uint32(len(pixels))

	results, _ := fn.Call(ctx,
		uint64(pixelOffset),
		uint64(width),
		uint64(height),
		uint64(outOffset),
	)

	if len(results) == 0 {
		return nil
	}

	count := int(results[0])
	if count > outCount {
		count = outCount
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
