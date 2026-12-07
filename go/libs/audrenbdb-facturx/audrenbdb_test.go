// Benchmarks of github.com/audrenbdb/facturx, a zero-dependency generator of
// Factur-X BASIC invoices: from its own model it writes the CII XML and draws
// a whole new PDF/A-3 around it (facturx.Generate). It has no CII reader, no
// extraction and no validation of an existing invoice, and it cannot embed an
// XML into an existing PDF, so Embed_* does not apply: only Write_Small is
// measured, on a hand-built model.
package audrenbench

import (
	"testing"

	"github.com/audrenbdb/facturx"
	"github.com/ritoon/invoice-bench/go/harness"
)

// einfach returns the content of EN16931_Einfach (harness.XMLSmall) written
// by hand in the library's model, which has no CII reader; harness.Write calls
// it once, outside the measurement, and ignores its argument.
//
// hand-built model. Where it departs from the example:
//   - the model has one VAT regime per invoice (InvoiceRequest.Regime): both
//     lines are at 19%, where the example has the second one at 7% (net
//     473.00, VAT 89.87 instead of 56.87);
//   - the seller needs a 14-digit SIRET that passes the library's checksum
//     (facturx.go:258-272) and the German seller has none: the placeholder is
//     the SIRET of the library's own tests (facturx_test.go:19);
//   - no notes, no seller identifier, GLN or tax number (FC), no item
//     identifiers (GTIN, seller ID): the model has none; the library always
//     writes the BASIC profile, unit code C62, EUR and French payment terms.
func einfach([]byte) (*facturx.InvoiceRequest, error) {
	return &facturx.InvoiceRequest{
		Number: "471102",
		Date:   "20180305",
		Seller: facturx.Contact{
			Name:        "Lieferant GmbH",
			Address:     "Lieferantenstraße 20",
			ZipCode:     "80333",
			City:        "München",
			CountryCode: "DE",
			Siret:       "12345678900006",
			VatNumber:   "DE123456789",
		},
		Buyer: facturx.Contact{
			Name:        "Kunden AG Mitte",
			Address:     "Kundenstraße 15",
			ZipCode:     "69876",
			City:        "Frankfurt",
			CountryCode: "DE",
		},
		Lines: []facturx.InvoiceLine{
			{Description: "Trennblätter A4", Quantity: 20, UnitPrice: 9.90},
			{Description: "Joghurt Banane", Quantity: 50, UnitPrice: 5.50},
		},
		Regime: facturx.VatStandard(19),
	}, nil
}

// write is the XML part of facturx.Generate, which checks the request and
// returns the CII XML as a string; the conversion to []byte is included.
func write(req *facturx.InvoiceRequest) ([]byte, error) {
	x, err := facturx.GenerateXMLOnly(req)
	return []byte(x), err
}

// hand-built model: Write_Lines is not measured.
func BenchmarkWrite_Small(b *testing.B) { harness.Write(b, harness.XMLSmall(b), einfach, write) }
