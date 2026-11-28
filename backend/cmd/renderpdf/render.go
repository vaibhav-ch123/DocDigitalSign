package main

/*
#cgo pkg-config: poppler-glib cairo-pdf pangocairo
#include <stdlib.h>
#include <poppler.h>
#include <cairo-pdf.h>
#include <pango/pangocairo.h>
*/
import "C"

import (
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"unsafe"

	"docdigitalsign/internal/pdfmodel"
)

func cairoError(status C.cairo_status_t) error {
	if status == C.CAIRO_STATUS_SUCCESS {
		return nil
	}
	return fmt.Errorf("PDF drawing: %s", C.GoString(C.cairo_status_to_string(status)))
}

func renderDocument(source, target string, fields []pdfmodel.Field) error {
	path, err := filepath.Abs(source)
	if err != nil {
		return err
	}
	uri := C.CString((&url.URL{Scheme: "file", Path: path}).String())
	defer C.free(unsafe.Pointer(uri))
	var openErr *C.GError
	doc := C.poppler_document_new_from_file(uri, nil, &openErr)
	if doc == nil {
		if openErr != nil {
			defer C.g_error_free(openErr)
		}
		return fmt.Errorf("unable to open source PDF")
	}
	defer C.g_object_unref(C.gpointer(unsafe.Pointer(doc)))
	pages := int(C.poppler_document_get_n_pages(doc))
	byPage := make(map[int][]pdfmodel.Field)
	for _, f := range fields {
		if f.Page < 1 || f.Page > pages {
			return fmt.Errorf("submitted field references missing page %d", f.Page)
		}
		byPage[f.Page] = append(byPage[f.Page], f)
	}
	output := C.CString(target)
	defer C.free(unsafe.Pointer(output))
	surface := C.cairo_pdf_surface_create(output, 1, 1)
	defer C.cairo_surface_destroy(surface)
	for i := 0; i < pages; i++ {
		if err := drawPage(surface, doc, i, byPage[i+1], filepath.Dir(target)); err != nil {
			return fmt.Errorf("page %d: %w", i+1, err)
		}
	}
	C.cairo_surface_finish(surface)
	return cairoError(C.cairo_surface_status(surface))
}

func drawPage(surface *C.cairo_surface_t, doc *C.PopplerDocument, index int, fields []pdfmodel.Field, dir string) error {
	page := C.poppler_document_get_page(doc, C.int(index))
	if page == nil {
		return fmt.Errorf("unable to load page")
	}
	defer C.g_object_unref(C.gpointer(unsafe.Pointer(page)))
	// Poppler reports the rotated crop box used by the PDF.js editor.
	var width, height C.double
	C.poppler_page_get_size(page, &width, &height)
	C.cairo_pdf_surface_set_size(surface, width, height)
	ctx := C.cairo_create(surface)
	defer C.cairo_destroy(ctx)
	C.poppler_page_render(page, ctx)
	for _, field := range fields {
		if err := drawField(ctx, field, float64(width), float64(height), dir); err != nil {
			return err
		}
	}
	C.cairo_show_page(ctx)
	return cairoError(C.cairo_status(ctx))
}

func drawField(ctx *C.cairo_t, f pdfmodel.Field, pageWidth, pageHeight float64, dir string) error {
	width, height := f.Width*pageWidth, f.Height*pageHeight
	C.cairo_save(ctx)
	defer C.cairo_restore(ctx)
	C.cairo_translate(ctx, C.double(f.X*pageWidth), C.double(f.Y*pageHeight))
	C.cairo_rectangle(ctx, 0, 0, C.double(width), C.double(height))
	C.cairo_clip(ctx)
	C.cairo_set_source_rgb(ctx, 0.05, 0.08, 0.10)
	switch {
	case len(f.Image) > 0:
		return drawImage(ctx, f.Image, width, height, dir)
	case f.Type == "checkbox":
		drawCheckbox(ctx, width, height, f.Checked != nil && *f.Checked)
	case f.Text != nil:
		drawText(ctx, *f.Text, width, height, f.Type == "signature" || f.Type == "initials")
	default:
		return fmt.Errorf("submitted field has no value")
	}
	return nil
}

func drawCheckbox(ctx *C.cairo_t, width, height float64, checked bool) {
	side := min(width, height)
	C.cairo_translate(ctx, C.double((width-side)/2), C.double((height-side)/2))
	C.cairo_scale(ctx, C.double(side), C.double(side))
	C.cairo_set_line_width(ctx, 0.07)
	C.cairo_rectangle(ctx, 0.05, 0.05, 0.9, 0.9)
	C.cairo_stroke(ctx)
	if checked {
		C.cairo_move_to(ctx, 0.18, 0.5)
		C.cairo_line_to(ctx, 0.40, 0.74)
		C.cairo_line_to(ctx, 0.84, 0.23)
		C.cairo_stroke(ctx)
	}
}

func drawImage(ctx *C.cairo_t, data []byte, width, height float64, dir string) error {
	// Cairo reads PNGs by filename. The API owns the private temporary directory.
	file, err := os.CreateTemp(dir, "signature-*.png")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(data)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	name := C.CString(file.Name())
	defer C.free(unsafe.Pointer(name))
	image := C.cairo_image_surface_create_from_png(name)
	defer C.cairo_surface_destroy(image)
	if err := cairoError(C.cairo_surface_status(image)); err != nil {
		return err
	}
	w, h := float64(C.cairo_image_surface_get_width(image)), float64(C.cairo_image_surface_get_height(image))
	scale := min(width/w, height/h)
	C.cairo_translate(ctx, C.double((width-w*scale)/2), C.double((height-h*scale)/2))
	C.cairo_scale(ctx, C.double(scale), C.double(scale))
	C.cairo_set_source_surface(ctx, image, 0, 0)
	C.cairo_paint(ctx)
	return nil
}

func drawText(ctx *C.cairo_t, text string, width, height float64, signature bool) {
	layout := C.pango_cairo_create_layout(ctx)
	defer C.g_object_unref(C.gpointer(unsafe.Pointer(layout)))
	family, maxSize := "DejaVu Sans", 14.0
	if signature {
		family, maxSize = "DejaVu Serif Italic", 20
	}
	desc := C.CString(family)
	defer C.free(unsafe.Pointer(desc))
	font := C.pango_font_description_from_string(desc)
	defer C.pango_font_description_free(font)
	C.pango_layout_set_wrap(layout, C.PANGO_WRAP_WORD_CHAR)
	C.pango_layout_set_width(layout, C.int(max(1, math.Min(width*C.PANGO_SCALE, math.MaxInt32))))
	value := C.CString(text)
	defer C.free(unsafe.Pointer(value))
	C.pango_layout_set_text(layout, value, C.int(len(text)))
	measure := func(size float64) (float64, float64) {
		C.pango_font_description_set_absolute_size(font, C.double(max(1, math.Floor(size*C.PANGO_SCALE))))
		C.pango_layout_set_font_description(layout, font)
		var w, h C.int
		C.pango_layout_get_size(layout, &w, &h)
		return float64(w) / C.PANGO_SCALE, float64(h) / C.PANGO_SCALE
	}
	// Fit shaped and wrapped text to its assigned rectangle.
	low, high := 0.0, min(height, maxSize)
	for range 16 {
		mid := (low + high) / 2
		w, h := measure(mid)
		if w <= width && h <= height {
			low = mid
		} else {
			high = mid
		}
	}
	_, h := measure(low)
	C.cairo_move_to(ctx, 0, C.double(max(0, (height-h)/2)))
	C.pango_cairo_show_layout(ctx, layout)
}
