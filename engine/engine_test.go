package engine

import (
	"context"
	"math"
	"testing"
)

func setupEngine(t *testing.T) *Engine {
	t.Helper()
	e, err := New(context.Background())
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}
	t.Cleanup(func() { e.Close(context.Background()) })
	return e
}

func TestSineWave(t *testing.T) {
	e := setupEngine(t)
	samples := e.SineWave(10, 0.0, 1.0, 1.0)
	if len(samples) != 10 {
		t.Fatalf("expected 10 samples, got %d", len(samples))
	}
	if math.Abs(float64(samples[0])) > 0.01 {
		t.Fatalf("sin(0) should be ~0, got %f", samples[0])
	}
}

func TestSineWaveAmplitude(t *testing.T) {
	e := setupEngine(t)
	samples := e.SineWave(100, 0.0, 1.0, 2.0)
	for _, v := range samples {
		if v > 2.1 || v < -2.1 {
			t.Fatalf("sample %f exceeds amplitude 2.0", v)
		}
	}
}

func TestNoiseWave(t *testing.T) {
	e := setupEngine(t)
	samples := e.NoiseWave(50, 0.0, 0.5)
	if len(samples) != 50 {
		t.Fatalf("expected 50 samples, got %d", len(samples))
	}
	for _, v := range samples {
		if v < -1.0 || v > 1.0 {
			t.Fatalf("noise value %f out of [-1,1]", v)
		}
	}
}

func TestBrailleEncode(t *testing.T) {
	e := setupEngine(t)

	if r := e.BrailleEncode(0); r != 0x2800 {
		t.Fatalf("empty braille should be U+2800, got %U", r)
	}
	if r := e.BrailleEncode(0xFF); r != 0x28FF {
		t.Fatalf("full braille should be U+28FF, got %U", r)
	}
	if r := e.BrailleEncode(0x01); r != 0x2801 {
		t.Fatalf("dot1 braille should be U+2801, got %U", r)
	}
}

func TestBrailleRender(t *testing.T) {
	e := setupEngine(t)

	// 2x4 all on = one full braille char
	pixels := make([]byte, 8)
	for i := range pixels {
		pixels[i] = 1
	}
	runes := e.BrailleRender(pixels, 2, 4)
	if len(runes) != 1 {
		t.Fatalf("expected 1 braille char, got %d", len(runes))
	}
	if runes[0] != 0x28FF {
		t.Fatalf("expected U+28FF, got %U", runes[0])
	}
}

func TestSpringUpdate(t *testing.T) {
	e := setupEngine(t)

	// At rest at target
	pos, vel := e.SpringUpdate(1.0, 0.0, 1.0, 0.016, 4.0, 0.5)
	if math.Abs(float64(pos-1.0)) > 0.001 {
		t.Fatalf("at target, pos should stay ~1, got %f", pos)
	}
	if math.Abs(float64(vel)) > 0.001 {
		t.Fatalf("at target, vel should be ~0, got %f", vel)
	}

	// Move toward target
	pos, _ = e.SpringUpdate(0.0, 0.0, 1.0, 0.016, 4.0, 0.5)
	if pos <= 0.0 {
		t.Fatalf("should move toward target, got pos=%f", pos)
	}
}

func TestSpringConverges(t *testing.T) {
	e := setupEngine(t)

	pos := float32(0.0)
	vel := float32(0.0)
	target := float32(1.0)
	for i := 0; i < 1000; i++ {
		pos, vel = e.SpringUpdate(pos, vel, target, 0.016, 4.0, 1.0)
	}
	if math.Abs(float64(pos-target)) > 0.01 {
		t.Fatalf("spring should converge to target, got %f", pos)
	}
}

func TestParticlesUpdate(t *testing.T) {
	e := setupEngine(t)

	particles := []Particle{
		{X: 5, Y: 5, VX: 10, VY: 0},
	}
	e.ParticlesUpdate(particles, 0.1, 0.0, 100, 100)
	if math.Abs(float64(particles[0].X-6.0)) > 0.01 {
		t.Fatalf("expected x~6, got %f", particles[0].X)
	}
}

func TestParticlesBounce(t *testing.T) {
	e := setupEngine(t)

	particles := []Particle{
		{X: 99, Y: 50, VX: 50, VY: 0},
	}
	e.ParticlesUpdate(particles, 0.1, 0.0, 100, 100)
	if particles[0].VX >= 0 {
		t.Fatalf("expected negative vx after bounce, got %f", particles[0].VX)
	}
}

func TestHexDistance(t *testing.T) {
	e := setupEngine(t)

	if d := e.HexDistance(0, 0, 0, 0); d != 0 {
		t.Fatalf("same cell distance should be 0, got %d", d)
	}
	if d := e.HexDistance(0, 0, 1, 0); d != 1 {
		t.Fatalf("adjacent cell distance should be 1, got %d", d)
	}
	if d := e.HexDistance(0, 0, 2, 0); d != 2 {
		t.Fatalf("distance should be 2, got %d", d)
	}
}

func TestHexRing(t *testing.T) {
	e := setupEngine(t)

	cells := e.HexRing(0, 0, 0)
	if len(cells) != 1 {
		t.Fatalf("ring 0 should have 1 cell, got %d", len(cells))
	}

	cells = e.HexRing(0, 0, 1)
	if len(cells) != 6 {
		t.Fatalf("ring 1 should have 6 cells, got %d", len(cells))
	}
	for _, c := range cells {
		d := e.HexDistance(0, 0, c.Q, c.R)
		if d != 1 {
			t.Fatalf("ring-1 cell (%d,%d) at distance %d, expected 1", c.Q, c.R, d)
		}
	}
}

func TestMorphCompute(t *testing.T) {
	e := setupEngine(t)

	// At step 0, should be source
	runes := e.MorphCompute("Hello", "World", 0.0)
	if len(runes) != 5 {
		t.Fatalf("expected 5 runes, got %d", len(runes))
	}
	if runes[0] != 'H' {
		t.Fatalf("at step 0, first char should be H, got %c", runes[0])
	}

	// At step 1, should be destination
	runes = e.MorphCompute("Hello", "World", 1.0)
	if runes[0] != 'W' {
		t.Fatalf("at step 1, first char should be W, got %c", runes[0])
	}
	if runes[4] != 'd' {
		t.Fatalf("at step 1, last char should be d, got %c", runes[4])
	}
}
