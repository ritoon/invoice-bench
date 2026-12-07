package xinvbench

import (
	"bytes"
	"io"
	"path/filepath"
	"testing"
	"time"

	"github.com/knieriem/xinv/facturx"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/ritoon/invoice-bench/go/harness"
)

// xinv creates Factur-X invoices from its own model (package bl, on top of
// GOBL); it reads neither PDF nor XML. Its public PDF step, facturx.WriteDoc,
// attaches a given XML to a given PDF: factur-x.xml with AFRelationship
// Source, the sRGB output intent and the Factur-X XMP (profile EN 16931),
// then pdfcpu optimizes and writes the document. The number, date and
// supplier name go into the XMP: those of XMLSmall (EN16931_Einfach).
var invoice = facturx.InvoiceData{
	Code:         "471102",
	IssueTime:    time.Date(2018, 3, 5, 0, 0, 0, 0, time.UTC),
	SupplierName: "Lieferant GmbH",
}

func embed(p, x []byte) ([]byte, error) {
	inv := invoice
	inv.ZUGFeRDV2XML = x
	var buf bytes.Buffer
	err := facturx.WriteDoc(&buf, p, &inv)
	return buf.Bytes(), err
}

// extract only checks the round trip, outside the measurement: xinv has no
// extraction, so the attachment is read back with the pdfcpu fork it builds on.
func extract(p []byte) ([]byte, error) {
	aa, err := api.ExtractAttachmentsRaw(bytes.NewReader(p), "", nil, nil)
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

func BenchmarkEmbed_Small(b *testing.B) {
	harness.Embed(b, harness.HostPDF(b), harness.XMLSmall(b), embed, extract)
}
