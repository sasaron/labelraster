// Package raster turns rendered pages into 1-bit bitmaps on a printer's dot grid. The types here are
// aliases of the types in internal/raster, which document their fields.
package raster

import "github.com/sasaron/labelraster/internal/raster"

// Threshold renders at the dot grid and thresholds.
type Threshold = raster.Threshold

// Supersample renders at a multiple of the dot grid and averages.
type Supersample = raster.Supersample

// Snap supersamples and redraws 1D barcodes with whole-dot modules.
type Snap = raster.Snap
