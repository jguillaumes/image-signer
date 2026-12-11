# AGENTS.md — Plan mode

This file provides guidance to agents when working with code in this repository.

## Non-obvious architectural constraints

- **`go/internal/annotator` must stay Qt-free**: The annotator package is imported by both the CLI and the GUI. Any Qt import would force the CLI to link against Qt. Keep all Qt code in `go/internal/gui`.

- **FITS I/O is the only cgo boundary**: Only `go/internal/annotator/fits.go` uses cgo (CFITSIO). All other packages are pure Go. New format support should be pure Go unless a C library is unavoidable.

- **Font rendering uses embedded Go fonts** (`golang.org/x/image/font/gofont/gobold` and `goregular`) — no host font dependency. Changing font families requires updating these imports and verifying the textbox size calculations still hold.

- **Output format is determined by file extension, not by content**: `imageFormat()` in `annotate.go` switches on the extension. The architecture has no MIME sniffing. Adding a format requires both extension registration there and a writer.

- **Worker goroutine + Qt timer pattern in GUI**: the GUI dispatches annotation to a goroutine and uses a Qt timer to poll for completion and update the UI. This is because Qt requires all widget updates on the main thread and Go's goroutines cannot safely call Qt directly. Any new long-running GUI operation must follow this pattern.

- **CI workflow never runs on push to master**: builds are only triggered by `workflow_dispatch` or a published GitHub Release. There is no continuous test CI — the only automated gate is the packaging build at release time.

- **Linux packaging targets amd64 only** (tarball and Flatpak). macOS targets arm64 only. There is no cross-architecture support in the build scripts.
