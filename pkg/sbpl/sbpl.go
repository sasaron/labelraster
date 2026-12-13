// Package sbpl encodes bitmaps as SATO SBPL graphic commands (experimental). The types here are
// aliases of the types in internal/sbpl, which document their fields.
package sbpl

import (
	"github.com/sasaron/labelraster/internal/sbpl"
	"github.com/sasaron/labelraster/pkg/labelraster"
)

// Model holds the ESC+G size limits of a printer.
type Model = sbpl.Model

// Limits of SATO CL4NX printers at 203, 305 and 609 dpi.
var (
	CL4NX203 = sbpl.CL4NX203
	CL4NX305 = sbpl.CL4NX305
	CL4NX609 = sbpl.CL4NX609
)

// ErrTooLarge is returned when a bitmap exceeds the model's limits.
var ErrTooLarge = sbpl.ErrTooLarge

// Options configure Encode.
type Options = sbpl.Options

// Encode returns b as a single SBPL job.
func Encode(b labelraster.Bitmap, m Model, opt Options) ([]byte, error) {
	return sbpl.Encode(b, m, opt)
}
