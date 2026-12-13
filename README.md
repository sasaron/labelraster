# labelraster

[![release](https://img.shields.io/github/v/release/sasaron/labelraster)](https://github.com/sasaron/labelraster/releases)
[![go.dev docs](https://img.shields.io/badge/go.dev-docs-007d9c?logo=go&logoColor=white)](https://pkg.go.dev/github.com/sasaron/labelraster)
[![ci](https://img.shields.io/github/actions/workflow/status/sasaron/labelraster/ci.yml?branch=main&label=ci&logo=github)](https://github.com/sasaron/labelraster/actions/workflows/ci.yml)
[![openssf scorecard](https://api.scorecard.dev/projects/github.com/sasaron/labelraster/badge)](https://scorecard.dev/viewer/?uri=github.com/sasaron/labelraster)

Go library for printing PDF labels on thermal printers without breaking barcodes.

Carriers return shipping labels as PDFs. Most thermal printers cannot print PDFs, so the PDF is rasterized and sent as an image. At 203 dpi a barcode module rarely lands on the dot grid, and ordinary rasterization turns bars of the same width into 2 and 3 dots. labelraster finds 1D barcodes on the page and redraws them so every bar and space is a whole number of dots.

- Pure Go, no cgo. The `pdfium` package renders PDFs with [go-pdfium](https://github.com/klippa-app/go-pdfium) in WebAssembly mode. The other packages do not depend on it, so you can bring your own renderer.
- Output as ZPL (`^GFA`) or SBPL (`ESC+G`, experimental).
- Horizontal and vertical barcodes, embedded as vector paths or images.

## Requirements

- Go 1.26 or later

## Install

```sh
go get github.com/sasaron/labelraster
```

The packages to import are under `pkg/`:

| Package | Description |
| --- | --- |
| `github.com/sasaron/labelraster/pkg/labelraster` | `Bitmap`, `Density`, and the `Source` and `Rasterizer` interfaces |
| `github.com/sasaron/labelraster/pkg/pdfium` | Renders PDF pages with PDFium (WebAssembly). Adds about 12 MB to a binary |
| `github.com/sasaron/labelraster/pkg/raster` | Rasterizers that turn a `Source` into a `Bitmap`: `Threshold`, `Supersample`, `Snap` |
| `github.com/sasaron/labelraster/pkg/zpl` | Encodes a bitmap as ZPL |
| `github.com/sasaron/labelraster/pkg/sbpl` | Encodes a bitmap as SBPL |
| `github.com/sasaron/labelraster/pkg/rawprint` | Sends data to TCP port 9100 |

The types in these packages are aliases of the implementation under `internal/`. The doc comments there describe the fields and the methods.

## Usage

```go
import (
	"github.com/sasaron/labelraster/pkg/labelraster"
	"github.com/sasaron/labelraster/pkg/pdfium"
	"github.com/sasaron/labelraster/pkg/raster"
	"github.com/sasaron/labelraster/pkg/rawprint"
	"github.com/sasaron/labelraster/pkg/zpl"
)
```

```go
r, err := pdfium.NewRenderer()
if err != nil {
	log.Fatal(err)
}
defer r.Close()

doc, err := r.Open(pdf)
if err != nil {
	log.Fatal(err)
}
defer doc.Close()

b, err := doc.Rasterize(0, labelraster.DPI203, raster.Snap{})
if err != nil {
	log.Fatal(err)
}

err = rawprint.Send(ctx, "192.0.2.10", zpl.Encode(b, zpl.Options{}))
```

## Guides

- [docs/rasterizers.md](docs/rasterizers.md): the three rasterizers, how `Snap` redraws barcodes, and measured bar widths
- [docs/support-scope.md](docs/support-scope.md): output formats, how output is checked, and limitations

## Development

```sh
go vet ./...
go test ./...
go test -race -short ./...
golangci-lint run
```

`-short` skips the tests that render PDFs. To regenerate the PDF fixtures, run `go test ./pkg/labelraster -run TestGenerateFixtures -update`.

## License

MIT
