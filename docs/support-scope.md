# Support scope

## Output

- ZPL: `^GFA` graphic fields. Bitmaps larger than one field are split into bands.
- SBPL: `ESC+G` graphic commands. Experimental. `Encode` returns `ErrTooLarge` when a bitmap exceeds the limits of the given `Model`.
- `rawprint` sends data to TCP port 9100. It does not report whether the printer finished printing.

## How output is checked

- ZPL output is checked by rendering it back with [zebrash](https://github.com/ingridhq/zebrash).
- SBPL output is checked only against the examples in the SATO programming reference.
- Not yet tested on a printer, with a scanner, or with real carrier PDFs.

## Limitations

- Text in PDFs without embedded fonts may not render in WebAssembly mode (not verified).
- 2D codes are not modified.
- A `pdfium.Renderer` runs one PDFium instance and is not safe for concurrent use.
