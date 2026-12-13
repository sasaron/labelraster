# Rasterizers

A rasterizer turns a page (`labelraster.Source`) into a bitmap on the printer's dot grid (`labelraster.Bitmap`). The `raster` package has three.

| Rasterizer | How | Barcode widths |
| --- | --- | --- |
| `Threshold` | Render at the dot grid and threshold | Uneven |
| `Supersample` | Render at N times the grid and average | Uneven |
| `Snap` | Supersample, detect 1D barcodes, redraw with whole-dot modules | Even |

## Snap

`Snap` keeps the barcode centered. When rounding makes it wider, it keeps at least `QuietModules` modules of quiet zone, or falls back to a narrower module. Everything outside barcodes is rendered as `Supersample` renders it.

`Snap` changes the printed width of a barcode slightly, because the module is rounded to whole dots. It leaves a barcode as `Supersample` renders it when the module would be smaller than `MinModule` dots, when element widths do not fit a few classes (for example bars drawn thinner than spaces), or when there is no quiet zone.

## Measured widths

Measured on the test label in `pkg/labelraster/testdata` (0.3 mm module, Code 128 and Codabar):

| Density | `Threshold` 1-module bars | `Snap` 1-module bars |
| --- | --- | --- |
| 8 dots/mm (203 dpi) | 1 to 3 dots | 2 dots |
| 12 dots/mm (305 dpi) | 2 to 4 dots | 4 dots |
| 24 dots/mm (609 dpi) | 6 to 8 dots | 7 dots |

## Bringing your own renderer

Only `pdfium` depends on go-pdfium. To use another renderer, implement `labelraster.Source` and pass it to a rasterizer's `Rasterize` method.
