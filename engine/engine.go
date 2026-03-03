package engine

import (
	"context"

	"github.com/s3nik/agentgallery/embedded"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

// Engine manages the wazero runtime and all compiled WASM modules.
type Engine struct {
	runtime wazero.Runtime

	modParticles api.Module
	modSprings   api.Module
	modBraille   api.Module
	modWaves     api.Module
	modGridmath  api.Module
	modMorph     api.Module
}

// New creates a new WASM engine, compiling and instantiating all embedded modules.
func New(ctx context.Context) (*Engine, error) {
	r := wazero.NewRuntime(ctx)

	e := &Engine{runtime: r}

	var err error

	e.modParticles, err = r.Instantiate(ctx, embedded.ParticlesWasm)
	if err != nil {
		r.Close(ctx)
		return nil, err
	}

	e.modSprings, err = r.Instantiate(ctx, embedded.SpringsWasm)
	if err != nil {
		r.Close(ctx)
		return nil, err
	}

	e.modBraille, err = r.Instantiate(ctx, embedded.BrailleWasm)
	if err != nil {
		r.Close(ctx)
		return nil, err
	}

	e.modWaves, err = r.Instantiate(ctx, embedded.WavesWasm)
	if err != nil {
		r.Close(ctx)
		return nil, err
	}

	e.modGridmath, err = r.Instantiate(ctx, embedded.GridmathWasm)
	if err != nil {
		r.Close(ctx)
		return nil, err
	}

	e.modMorph, err = r.Instantiate(ctx, embedded.MorphWasm)
	if err != nil {
		r.Close(ctx)
		return nil, err
	}

	return e, nil
}

// Close releases all WASM resources.
func (e *Engine) Close(ctx context.Context) error {
	return e.runtime.Close(ctx)
}
