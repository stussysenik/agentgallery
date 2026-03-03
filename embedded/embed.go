package embedded

import _ "embed"

//go:embed particles.wasm
var ParticlesWasm []byte

//go:embed springs.wasm
var SpringsWasm []byte

//go:embed braille.wasm
var BrailleWasm []byte

//go:embed waves.wasm
var WavesWasm []byte

//go:embed gridmath.wasm
var GridmathWasm []byte

//go:embed morph.wasm
var MorphWasm []byte
