# Native editor suite for animations and tile-based levels

A Gani animation editor and a level editor in one interface, with world, particle and script tools. Runs natively on Windows, macOS and Linux, and in the browser as WebAssembly. Built on Stefan/39sters level editor work.

![Level editor with a level and tileset open](docs/screenshot.png)

## Download

Get the build for your system from the [latest release](https://github.com/MorenoLand/GScript.Suite/releases/latest). Installed copies update themselves from the same releases.

| System | File |
| --- | --- |
| Windows (x64) | `GSuite-windows-amd64.exe` |
| macOS (Intel) | `GSuite-darwin-amd64.zip` |
| Linux (x64, Debian/Ubuntu) | `GSuite-linux-amd64.deb` |

## Tools

| Tool | What it does |
| --- | --- |
| Gani editor | Edit `.gani` animations, sprites, effects, sounds and Movie Mode scenes, and export GIF or video previews |
| Level editor | Build `.nw`, `.graal` and `.zelda` levels with layers, NPC scripts, tiles and objects, and try them in play mode |
| Level generator | Paint a terrain map, then generate linked `.nw` levels and a `.gmap` |
| GMAP generator | Assemble and save connected world maps |
| ParticleEmu | Preview GS2 particle effects with raw code, visual and node graph editors |
| Setshape2 / setimgpart editor | Build tile shapes and generate GS1 or GS2 output |
| Code beautifier | Format GraalScript code |
| Theme editor | Restyle the editor with custom CSS |
| GScript reference | Look up GraalScript functions from api.gscript.dev and search your own script folders |
| MCP server | Let AI agents drive the desktop app to build content and view the results; see [docs/mcp.md](docs/mcp.md) |

## Build from source

Requires Go 1.26 or newer.

```sh
go build -trimpath -ldflags="-s -w -H=windowsgui" -o bin/GSuite.exe .   # Windows
go build -trimpath -ldflags="-s -w" -o bin/GSuite .                     # macOS, Linux
```

macOS and Linux builds need `CGO_ENABLED=1` and a C compiler. On Debian and Ubuntu:

```sh
sudo apt-get install gcc pkg-config libwayland-dev libx11-dev libx11-xcb-dev libxkbcommon-x11-dev libgles2-mesa-dev libegl1-mesa-dev libffi-dev libxcursor-dev libvulkan-dev
```

Browser build:

```sh
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o web/GSuite2.wasm .
cd web && python -m http.server 8080
```

Tests:

```sh
go test ./...
```

## "Legal Stoof"

This is a fan project, not affiliated with [GraalOnline](https://www.graalonline.com) or [ToonsLab](https://www.toonslab.com). Some default images, sprites, and the favicon included here come with the official Graal client. All Graal-related assets belong to their respective owners. This project makes no money and is for educational/fan purposes only.

If you're a copyright holder and want something removed, contact [denveous@moreno.land](mailto:denveous@moreno.land) and I'll take it down.
