# Image Signer

Image Signer draws a compact metadata textbox (title, date, location,
instrument, exposure, author, copyright and processing notes) onto an
astronomical or ordinary image and saves the result as a separate file. It
reads FITS, TIFF and JPEG images and fills in the metadata it finds.

> **FITS images are scientific data.** An annotated copy contains a visible
> textbox and is a rendered image, not a FITS file. Keep the original for
> analysis; Image Signer never intentionally overwrites its input.

There are two editions of the program. Pick the one that fits your platform:

| | [Native macOS app](./swift/README.md) | [Go / Qt edition](./go/README.md) |
| --- | --- | --- |
| Platforms | macOS 13+ on Apple silicon | Linux (x86_64) and macOS |
| Interface | Native SwiftUI window | Qt Widgets GUI **and** command line |
| Input | JPEG, PNG, TIFF, FITS | JPEG, TIFF, FITS |
| Output | JPEG, PNG or TIFF from any input | TIFF → TIFF, PNG or JPEG; FITS and JPEG → PNG or JPEG |
| Live preview | yes | no |
| Flip / rotate before export | yes | no |
| EXIF written to JPEG/PNG | no | yes |
| Packages | DMG | Flatpak, `.tar.gz` |
| User guide | [swift/README.md](./swift/README.md) | [go/README.md](./go/README.md) |
| Maintainer guide | [swift/TECHNICAL.md](./swift/TECHNICAL.md) | [go/TECHNICAL.md](./go/TECHNICAL.md) |

[![macOS app](./swift/assets/gui-mockup.svg)](./swift/README.md)
[![Go / Qt GUI](./go/assets/gui-mockup.svg)](./go/README.md)

## Downloads

Each [GitHub release](https://github.com/jguillaumes/image-signer/releases)
carries the macOS arm64 DMG (the native app) and the Linux x86_64 Flatpak and
binary tarball (the Go edition). Release assets are built by the
[`Build packages`](./.github/workflows/build-packages.yml) workflow.

## Repository layout

| Path | Contents |
| --- | --- |
| [`swift/`](./swift) | Native macOS app (SwiftPM). Run `swift build` / `swift test` here. |
| [`go/`](./go) | Go implementation (CLI and Qt GUI), Flatpak manifest and Linux packaging. Run every Go command here. |
| [`scripts/`](./scripts) | Release packaging scripts used by CI: `build-macos-dmg.sh` (from `swift/`) and `build-linux-tarball.sh` (from `go/`). |
| [`assets/`](./assets) | Shared application icons. |
| [`docs/`](./docs) | Cross-cutting notes: the [security review](./docs/SECURITY-REVIEW.md) and the original [Swift migration plan](./docs/SWIFT_MIGRATION.md). |
| [`CHANGELOG.md`](./CHANGELOG.md) | User-visible changes by release. |
| [`AGENTS.md`](./AGENTS.md) | Guidance for coding agents working in this repository. |

## License

Image Signer is dedicated to the public domain under
[CC0 1.0 Universal](./LICENSE).
