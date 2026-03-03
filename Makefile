.PHONY: all wasm-build go-test run clean

all: wasm-build go-test

wasm-build:
	cd wasm && cargo build --release --target wasm32-unknown-unknown
	cp wasm/target/wasm32-unknown-unknown/release/particles.wasm embedded/
	cp wasm/target/wasm32-unknown-unknown/release/springs.wasm embedded/
	cp wasm/target/wasm32-unknown-unknown/release/braille.wasm embedded/
	cp wasm/target/wasm32-unknown-unknown/release/waves.wasm embedded/
	cp wasm/target/wasm32-unknown-unknown/release/gridmath.wasm embedded/
	cp wasm/target/wasm32-unknown-unknown/release/morph.wasm embedded/

go-test: wasm-build
	go test ./...

run: wasm-build
	go run .

clean:
	cd wasm && cargo clean
	rm -f embedded/*.wasm
