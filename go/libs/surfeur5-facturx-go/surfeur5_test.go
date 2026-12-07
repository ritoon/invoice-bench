// Benchmarks of github.com/surfeur5/facturx-go: Generate writes CII XML from
// the library's own model, Attach embeds an XML into an existing PDF through
// pdfcpu v0.13.0. Extract and Validate are exported but return
// ErrNotImplemented (facturx.go:112-115, 142-145), and there is no CII reader:
// Write_Small starts from a hand-built model, and the PDFs produced by Attach
// are read back with pdfcpu.
package surfeurbench

import (
	"bytes"
	"io"
	"path/filepath"
	"testing"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/ritoon/invoice-bench/go/harness"
	"github.com/surfeur5/facturx-go"
)

// embed uses the default options: factur-x.xml, /AFRelationship /Alternative,
// MIME type application/xml; the conformance level (EN 16931 by default) is
// not written anywhere (facturx.go:73-75).
func embed(p, x []byte) ([]byte, error) { return facturx.Attach(p, x, facturx.AttachOptions{}) }

// extract reads back the PDF produced by Attach. The library's own Extract is
// not implemented, so this is pdfcpu's api.ExtractAttachmentsRaw, as in
// ../pdfcpu-pdfcpu, at the version the library requires (v0.13.0).
func extract(pdf []byte) ([]byte, error) {
	aa, err := api.ExtractAttachmentsRaw(bytes.NewReader(pdf), "", nil, nil)
	if err != nil {
		return nil, err
	}
	for _, a := range aa {
		if filepath.Ext(a.FileName) == ".xml" {
			return io.ReadAll(a.Reader)
		}
	}
	return nil, io.EOF
}

const (
	noteOrder = "Rechnung gemäß Bestellung vom 01.03.2018."
	noteReg   = "Lieferant GmbH\t\t\t\t\nLieferantenstraße 20\t\t\t\t\n80333 München\t\t\t\t\nDeutschland\t\t\t\t\nGeschäftsführer: Hans Muster\nHandelsregisternummer: H A 123\n      "
)

// einfach returns the content of EN16931_Einfach (harness.XMLSmall) written
// by hand in the library's model, which has no CII reader; harness.Write calls
// it once, outside the measurement, and ignores its argument.
//
// hand-built model. Where it departs from the example: the model has no
// seller identifier, GLN or tax number (FC), no item GTIN, no gross price and
// no payment terms text (BT-20), so the due date of the terms (04.04.2018)
// goes in DueDate (BT-9), otherwise BR-CO-25 fails; the library computes
// nothing, the VAT breakdown and the totals are given; it always writes the
// business process BT-23, "M1" by default (generate.go:87-91).
func einfach([]byte) (facturx.Invoice, error) {
	due := time.Date(2018, 4, 4, 0, 0, 0, 0, time.UTC)
	return facturx.Invoice{
		Number:    "471102",
		TypeCode:  facturx.InvoiceTypeCommercial,
		IssueDate: time.Date(2018, 3, 5, 0, 0, 0, 0, time.UTC),
		Notes:     []facturx.Note{{Content: noteOrder}, {Content: noteReg, SubjectCode: "REG"}},
		Lines: []facturx.Line{
			{ID: "1", SellerAssignedID: "TB100A4", ProductName: "Trennblätter A4", UnitPrice: 9.90, Quantity: 20,
				UnitCode: "H87", VATRate: 19, VATCategoryCode: "S", LineTotal: 198},
			{ID: "2", SellerAssignedID: "ARNR2", ProductName: "Joghurt Banane", UnitPrice: 5.50, Quantity: 50,
				UnitCode: "H87", VATRate: 7, VATCategoryCode: "S", LineTotal: 275},
		},
		Seller: facturx.Party{
			Name:          "Lieferant GmbH",
			PostalAddress: facturx.Address{LineOne: "Lieferantenstraße 20", PostCode: "80333", CityName: "München", CountryCode: "DE"},
			VATID:         "DE123456789",
		},
		Buyer: facturx.Party{
			Name:          "Kunden AG Mitte",
			PostalAddress: facturx.Address{LineOne: "Kundenstraße 15", PostCode: "69876", CityName: "Frankfurt", CountryCode: "DE"},
		},
		Currency: "EUR",
		DueDate:  &due,
		VATBreakdowns: []facturx.VATBreakdown{
			{CalculatedAmount: 19.25, BasisAmount: 275, CategoryCode: "S", RatePercent: 7},
			{CalculatedAmount: 37.62, BasisAmount: 198, CategoryCode: "S", RatePercent: 19},
		},
		Totals: facturx.Totals{LineTotal: 473, TaxBasisTotal: 473, TaxTotal: 56.87, GrandTotal: 529.87, DuePayable: 529.87},
	}, nil
}

func write(inv facturx.Invoice) ([]byte, error) { return facturx.Generate(inv) }

// hand-built model: Write_Lines is not measured.
func BenchmarkWrite_Small(b *testing.B) { harness.Write(b, harness.XMLSmall(b), einfach, write) }

// BenchmarkEmbed_Small fails on purpose: the PDF produced on the host with
// object streams does not read back (see TestEmbedOutputSize).
func BenchmarkEmbed_Small(b *testing.B) {
	harness.Embed(b, harness.HostPDF(b), harness.XMLSmall(b), embed, extract)
}
