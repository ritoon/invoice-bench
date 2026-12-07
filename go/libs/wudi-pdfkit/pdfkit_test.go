package pdfkitbench

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ritoon/invoice-bench/go/harness"
	"github.com/wudi/pdfkit/extractor"
	"github.com/wudi/pdfkit/ir"
)

// github.com/wudi/pdfkit is a generic PDF library: it knows nothing about
// Factur-X. This module is a floor for extraction only, through its default
// pipeline (raw objects, decoded streams, semantic document) and its
// extractor, as its cmd/extract does.

// Names of the invoice attachment in Factur-X, ZUGFeRD 2 and ZUGFeRD 1
// documents, and in XRechnung documents embedded in a PDF.
var invoiceNames = []string{"factur-x.xml", "zugferd-invoice.xml", "xrechnung.xml"}

func isInvoice(name string) bool {
	for _, n := range invoiceNames {
		if strings.EqualFold(name, n) {
			return true
		}
	}
	return false
}

func extract(pdf []byte) ([]byte, error) {
	doc, err := ir.NewDefault().Parse(context.Background(), bytes.NewReader(pdf))
	if err != nil {
		return nil, err
	}
	ext, err := extractor.New(doc.Decoded())
	if err != nil {
		return nil, err
	}
	for _, f := range ext.ExtractEmbeddedFiles() {
		if isInvoice(f.Name) {
			return f.Data, nil
		}
	}
	return nil, errors.New("no factur-x.xml, zugferd-invoice.xml or xrechnung.xml attachment")
}

func BenchmarkExtract_Small(b *testing.B)    { harness.Extract(b, harness.PDFSmall(b), extract) }
func BenchmarkExtract_Large(b *testing.B)    { harness.Extract(b, harness.PDFLarge(b), extract) }
func BenchmarkExtract_Minimum(b *testing.B)  { harness.Extract(b, harness.PDFMinimum(b), extract) }
func BenchmarkExtract_Extended(b *testing.B) { harness.Extract(b, harness.PDFExtended(b), extract) }

func TestSurvey(t *testing.T) { harness.SurveyExtract(t, extract) }
