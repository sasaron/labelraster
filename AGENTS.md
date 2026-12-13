# labelraster

Go library that rasterizes PDF labels to a thermal printer's dot grid and sends them as ZPL or SBPL. No cgo.

## Rules

- Code lives under `internal/`; `pkg/` is what callers import. The module root has no package.
- `internal/labelraster` imports only the standard library.
- `internal/<name>` (`pdfium`, `raster`, `rawprint`, `sbpl`, `zpl`) imports only `internal/labelraster`, the standard library and external modules. Never a sibling package.
- Only `internal/pdfium` imports go-pdfium. Keep other packages free of it so they stay small.
- `pkg/labelraster` imports only `internal/labelraster` and the standard library.
- `pkg/<name>` imports only `internal/<name>` of the same name, `pkg/labelraster`, the standard library and external modules.
- Nothing under `internal/` imports `pkg/`. Tests under `pkg/` import `pkg/` packages, not `internal/` ones.
- depguard checks the import rules above from `.golangci.yaml`. Change both together.
- `pkg/` holds only type aliases, constants, variables and functions that call `internal/` in one statement: no logic. Export there only what users set or read.
- Unit tests and their test data stay in each package under `internal/` (`_test.go`, `testdata/`). Cross-package tests and examples go in `pkg/`; `pkg/labelraster` owns the PDF fixtures in its `testdata/`.
- Tests follow https://github.com/mavka-ai/unit-tests-skills: one behavior per test, names `TestUnit_Condition_Outcome`, literal expected values, public API first, no reliance on helper defaults.
- Tests that render PDFs skip with `-short`.
- Package names are short lowercase nouns. Identifiers do not repeat the package name (`zpl.Encode`, not `zpl.EncodeZPL`).
- Code and comments are in English. Comments are minimal.
- Workflows reference actions by tag; `.github/workflows/actions.lock` pins them to commits. After changing an action in a workflow, run `gh actions-lock` and commit the lockfile with it.

## Do not commit

- SATO programming reference copies or screenshots of them.
- Brother's SBPL emulation guide (redistribution prohibited).
- Code from zebrafy (LGPL-3.0) or zplgrf (GPL-3.0).

## Commands

```sh
go vet ./...
go test ./...
go test -race -short ./...
golangci-lint run
```
