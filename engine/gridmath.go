package engine

import (
	"context"
	"encoding/binary"
)

// HexDistance computes the distance between two hex cells in cube coordinates.
func (e *Engine) HexDistance(q1, r1, q2, r2 int32) int32 {
	ctx := context.Background()

	fn := e.modGridmath.ExportedFunction("hex_distance")
	if fn == nil {
		return 0
	}

	results, _ := fn.Call(ctx,
		uint64(uint32(q1)),
		uint64(uint32(r1)),
		uint64(uint32(q2)),
		uint64(uint32(r2)),
	)

	if len(results) == 0 {
		return 0
	}
	return int32(results[0])
}

// HexCell represents a hex cell in axial coordinates.
type HexCell struct {
	Q, R int32
}

// HexRing returns all hex cells in a ring at the given radius from center.
func (e *Engine) HexRing(centerQ, centerR, radius int32) []HexCell {
	ctx := context.Background()
	mem := e.modGridmath.Memory()

	fn := e.modGridmath.ExportedFunction("hex_ring")
	if fn == nil {
		return nil
	}

	// Max cells in a ring: 6 * radius (or 1 for radius 0)
	maxCells := 6 * int(radius)
	if radius == 0 {
		maxCells = 1
	}

	outOffset := uint32(0)

	results, _ := fn.Call(ctx,
		uint64(uint32(centerQ)),
		uint64(uint32(centerR)),
		uint64(uint32(radius)),
		uint64(outOffset),
	)

	if len(results) == 0 {
		return nil
	}

	count := int(results[0])
	if count > maxCells {
		count = maxCells
	}

	cells := make([]HexCell, count)
	for i := 0; i < count; i++ {
		offset := outOffset + uint32(i*8) // 2 * i32 = 8 bytes
		b, ok := mem.Read(offset, 8)
		if !ok {
			break
		}
		cells[i].Q = int32(binary.LittleEndian.Uint32(b[0:4]))
		cells[i].R = int32(binary.LittleEndian.Uint32(b[4:8]))
	}

	return cells
}
