package surfeurbench

import (
	"bytes"
	"testing"

	"github.com/ritoon/invoice-bench/go/harness"
)

// TestEmbedOutputSize documents why BenchmarkEmbed_Small fails for this
// library: Attach reads the host with pdfcpu's api.ReadContext and writes it
// back with api.WriteContext (attach.go:33, 114), without validating the
// context in between; pdfcpu v0.13.0 then drops the objects that the host
// stores in object streams (fonts among them), and the PDF comes out much
// smaller than its input, with dangling references.
func TestEmbedOutputSize(t *testing.T) {
	for _, h := range []harness.Sample{harness.HostPDF(t), harness.HostPDFClassic(t)} {
		out, err := embed(h.Data, harness.XMLSmall(t).Data)
		if err != nil {
			t.Fatalf("%s: %v", h.Name, err)
		}
		t.Logf("%s: in=%d out=%d objstm_in=%d", h.Name, len(h.Data), len(out), bytes.Count(h.Data, []byte("/ObjStm")))
	}
}
