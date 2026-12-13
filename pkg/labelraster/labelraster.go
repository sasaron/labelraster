// Package labelraster rasterizes PDF labels for thermal printers. The types here are aliases of the
// types in internal/labelraster, which document their fields and methods.
package labelraster

import "github.com/sasaron/labelraster/internal/labelraster"

// Bitmap is a 1-bit image. A set bit is a black dot.
type Bitmap = labelraster.Bitmap

// Density is the print head density in dots per millimeter.
type Density = labelraster.Density

// Common print head densities.
const (
	DPI203 = labelraster.DPI203
	DPI305 = labelraster.DPI305
	DPI609 = labelraster.DPI609
)

// RenderOptions disables anti-aliasing per object type.
type RenderOptions = labelraster.RenderOptions

// Source renders a page.
type Source = labelraster.Source

// Rasterizer turns a page into a bitmap.
type Rasterizer = labelraster.Rasterizer

// NewBitmap returns a white Bitmap. It panics if width or height is negative.
func NewBitmap(width, height int) Bitmap { return labelraster.NewBitmap(width, height) }
