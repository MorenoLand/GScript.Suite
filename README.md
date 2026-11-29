# Native Go editor suite for animation and tile-based level files

GScript.Suite2 is a Gio desktop and WASM editor suite built without a webview. It
edits Gani animations, `.nw` / legacy level files, GMap terrain worlds, particle
emitters and GS1/GS2 scripts. The window chrome, tabs, panels, dialogs, canvas
editors and code editor are all native Gio widgets.

## Build

    go build -trimpath -ldflags="-s -w -H=windowsgui" -o bin/GSuite2.exe .
    GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o bin/GSuite2.wasm .
    cp bin/GSuite2.wasm web/

Desktop builds keep media external in `bin/data` so the executable stays small:

    robocopy assets\data bin\data /E

The only executable artifact is `bin/GSuite2.exe`.

Linux, macOS and Android builds use the same package and need the platform
toolchain required by Gio (`CGO_ENABLED=1` and the platform C compiler; Android
also needs `gomobile` and the NDK):

    GOOS=linux GOARCH=amd64 CGO_ENABLED=1 go build -o bin/GSuite2-linux .
    GOOS=darwin GOARCH=arm64 CGO_ENABLED=1 go build -o bin/GSuite2-macos .
    gomobile build -target=android ./...

For the browser build, serve `web/` over HTTP:

    cd web
    python -m http.server 8080

## Tests

    go test ./...

The test suite parses every bundled Gani, byte-compares the `.nw` serializer
against the Suite output, renders the full shell, level editor, animation editor,
particle emulator, script editor and utility tools through Gio's headless GPU
backend, and checks the level, animation and particle formats.

## Layout

    assets/    embedded fonts, images, ganis, levels, sounds and icons
    theme/     colour tokens and metrics from the Suite stylesheet
    ui/        immediate-mode Gio widgets and text shaping
    levelfmt/  NW, legacy level and GRMAP terrain formats
    level/     native level document and renderer
    gani/      Gani parser, renderer and GIF export
    particle/  emitter parser and runtime
    script/    GS1/GS2 syntax highlighting
    fsutil/    desktop and browser file writes
    app/       window chrome, tabs, editors, dialogs and tools

## Platform notes

Desktop windows are frameless: the 32px title bar, drag region and window
buttons are drawn by the application. Browser builds render the same chrome into
the page canvas; downloads are used for save operations.
