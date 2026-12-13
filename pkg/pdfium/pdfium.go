// Package pdfium renders PDF pages with PDFium compiled to WebAssembly (no cgo). The types here are
// aliases of the types in internal/pdfium, which document their methods.
package pdfium

import "github.com/sasaron/labelraster/internal/pdfium"

// Renderer renders PDFs with PDFium. It is not safe for concurrent use.
type Renderer = pdfium.Renderer

// Document is an open PDF.
type Document = pdfium.Document

// Page is a page of a Document. It is a labelraster.Source.
type Page = pdfium.Page

// NewRenderer starts a PDFium instance. Close it when done.
func NewRenderer() (*Renderer, error) { return pdfium.NewRenderer() }
