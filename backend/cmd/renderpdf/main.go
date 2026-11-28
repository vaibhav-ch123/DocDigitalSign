//go:build cgo

// Command renderpdf flattens a PDF and its submitted fields. The API runs it
// in a separate process so a render deadline can interrupt native PDF decoding.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"docdigitalsign/internal/pdfmodel"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: renderpdf original.pdf completed.pdf")
		os.Exit(2)
	}
	var fields []pdfmodel.Field
	err := json.NewDecoder(os.Stdin).Decode(&fields)
	if err == nil {
		err = renderDocument(os.Args[1], os.Args[2], fields)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
