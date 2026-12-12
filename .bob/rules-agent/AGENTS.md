# AGENTS.md — Agent (coding) mode

This file provides guidance to agents when working with code in this repository.

## Non-obvious coding rules

- **QSettings bridge is mandatory**: Never call Qt `QSettings` string methods directly from Go. All string reads/writes must use `qSettingsValueString` / `qSettingsSetValueString` in `go/internal/gui/settings_bridge.go`, which calls `settings_bridge.cpp`. The MIQT `QAnyStringView` wrapper drops the backing string before QSettings finishes reading it.

- **FITS Y-axis inversion is required everywhere**: FITS row 0 is at the bottom; overlay row 0 is at the top. Any new FITS pixel-blending code must apply `fitsY = height - 1 - imageY`. Forgetting this produces a silently wrong result, not a crash.

- **Zero means "default" for two Config fields**: `Config.BoxWidthPercent == 0` selects 20%; `Config.JPEGQuality == 0` selects 80. These are sentinels, not error conditions. Callers must not validate them as "required".

- **Temp-file staging is in the writer, not in `Annotate`**: Each format writer (`annotateTIFF`, `annotateFITS`, `annotateJPEG`) creates a temp file in the destination directory and hard-links or renames on success. Do not add a second staging layer in `Annotate`.

- **Tests are white-box** (`package annotator`, not `package annotator_test`). Write new tests in the same package to access unexported helpers. All test helpers must call `t.Helper()`.

- **FITS test fixtures are written by hand** in `annotate_test.go` (functions `writeTestFITS`, `writeTestFITSRGB`, `writeTestFITSExtension`) because the test suite cannot depend on CFITSIO for fixture creation — CFITSIO is only used for the production reader/writer. Maintain this separation.

- Run `gofmt`, `go vet ./...`, and `go test ./...` (from `go/`) before every commit. There is no CI lint step beyond `go vet`.
