// Package zpl encodes bitmaps as Zebra ZPL graphic fields. The types here are aliases of the types
// in internal/zpl, which document their fields.
package zpl

import (
	"github.com/sasaron/labelraster/internal/zpl"
	"github.com/sasaron/labelraster/pkg/labelraster"
)

// Options configure Encode.
type Options = zpl.Options

// Encode returns b as a single ZPL label.
func Encode(b labelraster.Bitmap, opt Options) []byte { return zpl.Encode(b, opt) }
