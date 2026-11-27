# RomM Analogue Pocket Sync Plugin & CLI (Go)

A Go-based integration connecting your **Analogue Pocket** (and **Pocket Sync**) with your **RomM** server.

Features:
- **Bi-directional Save Syncing:** Discovers local `.sav` files across Analogue Pocket core directories (`/Saves/<core>/*.sav`), calculates SHA-1 checksums, and negotiates with RomM's Device Sync API (`/api/sync/negotiate`).
- **ROM Download:** Browse and stream download games directly into the Pocket's asset folder structure (`pocket/Assets/<platform>/common/`).
- **Extism WASM Support:** Compatible with Pocket Sync and pupdate plugin specifications via WebAssembly.
- **Standalone CLI:** Includes a native Go CLI binary for testing and standalone synchronization without needing Pocket Sync running.

---

## Project Structure

```
romm-pocket-plugin/
├── plugin.json              # Pocket Sync & pupdate manifest
├── cmd/
│   ├── wasm/main.go         # Pocket Sync Extism plugin (WASM entrypoints)
│   └── cli/main.go          # Standalone Go CLI tool
├── pkg/
│   ├── extismproto/proto.go # JSON protocol matching HostMessage/PluginMessage
│   ├── pocket/mapping.go    # Core <-> RomM platform slug mappings & asset paths
│   └── romm/client.go       # RomM REST API Client (Device registration, Sync negotiation, ROM downloads)
├── Makefile                 # Build automation
├── go.mod
└── go.sum
```

---

## 1. Quick Start: Using the CLI Tool

A pre-built native binary is available in `bin/romm-pocket-cli`.

Run it:
```bash
./bin/romm-pocket-cli
```

It will prompt you for:
1. **RomM Server URL** (e.g. `http://localhost:8080` or `https://romm.yourdomain.com`)
2. **RomM API Token**
3. **Analogue Pocket Mount Root** (e.g., `/Volumes/POCKET` or a local folder)

---

## 2. Compiling the Pocket Sync WebAssembly Plugin

Pocket Sync runs `.wasm` plugins via **Extism**. To compile the WASM binary:

Using mise:
```bash
mise run build-wasm
# or: mise run build:wasm
```

Or using TinyGo directly:
1. Ensure TinyGo and Binaryen (`wasm-opt`) are installed.
2. Run:
   ```bash
   tinygo build -o plugin.wasm -target wasip1 -buildmode=c-shared ./cmd/wasm/main.go
   ```
3. Place `plugin.json` and `plugin.wasm` into your Pocket Sync / pupdate plugins directory or publish as a GitHub Release.
# room-pocket-plugin
# room-pocket-plugin
