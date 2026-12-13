package labelraster_test

import (
	"context"
	"log"
	"os"

	"github.com/sasaron/labelraster/pkg/labelraster"
	"github.com/sasaron/labelraster/pkg/pdfium"
	"github.com/sasaron/labelraster/pkg/raster"
	"github.com/sasaron/labelraster/pkg/rawprint"
	"github.com/sasaron/labelraster/pkg/zpl"
)

// Print the first page of a carrier label on a 203 dpi Zebra printer.
func Example() {
	pdf, err := os.ReadFile("label.pdf")
	if err != nil {
		log.Fatal(err)
	}

	r, err := pdfium.NewRenderer()
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if closeErr := r.Close(); closeErr != nil {
			log.Print(closeErr)
		}
	}()

	doc, err := r.Open(pdf)
	if err != nil {
		log.Print(err)
		return
	}
	defer func() {
		if closeErr := doc.Close(); closeErr != nil {
			log.Print(closeErr)
		}
	}()

	b, err := doc.Rasterize(0, labelraster.DPI203, raster.Snap{})
	if err != nil {
		log.Print(err)
		return
	}

	if err := rawprint.Send(context.Background(), "192.0.2.10", zpl.Encode(b, zpl.Options{})); err != nil {
		log.Print(err)
		return
	}
}
