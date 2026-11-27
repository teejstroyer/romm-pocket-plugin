.PHONY: all build-cli build-wasm clean

all: build-cli

build-cli:
	go build -o bin/romm-pocket-cli ./cmd/cli

build-wasm:
	tinygo build -o plugin.wasm -target wasip1 -buildmode=c-shared ./cmd/wasm/main.go

clean:
	rm -rf bin plugin.wasm
