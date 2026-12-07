package seehuhnbench

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/ritoon/invoice-bench/go/harness"
	"seehuhn.de/go/pdf"
	"seehuhn.de/go/pdf/file"
	"seehuhn.de/go/pdf/nametree"
)

// seehuhn.de/go/pdf is a generic PDF library: it knows nothing about Factur-X.
// This module is a floor, the minimum cost of extracting and embedding an
// attachment with it, wired in with a few lines.

// ---------- Extraction: EmbeddedFiles name tree, then the catalog's /AF ----------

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

var errNoInvoice = errors.New("no factur-x.xml, zugferd-invoice.xml or xrechnung.xml attachment")

func extract(data []byte) ([]byte, error) {
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)), nil)
	if err != nil {
		return nil, err
	}
	c := pdf.NewCursor(r)
	cat := r.GetMeta().Catalog
	var specs []pdf.Object
	if names, err := c.Dict(cat.Names); err == nil && names != nil {
		tree, err := nametree.ExtractFromFile(r, names["EmbeddedFiles"])
		if err != nil {
			return nil, err
		}
		for _, fs := range tree.All() {
			specs = append(specs, fs)
		}
	}
	if af, err := c.Array(cat.AF); err == nil {
		specs = append(specs, af...)
	}
	for _, obj := range specs {
		spec, err := c.Decode(obj, file.ExtractSpecification)
		if err != nil {
			return nil, err
		}
		name := spec.FileNameUnicode.String()
		if name == "" {
			name = spec.FileName
		}
		if !isInvoice(name) {
			continue
		}
		s := spec.EmbeddedFiles["UF"]
		if s == nil {
			s = spec.EmbeddedFiles["F"]
		}
		if s == nil {
			return nil, fmt.Errorf("%s: no embedded file stream", name)
		}
		var buf bytes.Buffer
		if err := s.WriteData(&buf); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	}
	return nil, errNoInvoice
}

func BenchmarkExtract_Small(b *testing.B)    { harness.Extract(b, harness.PDFSmall(b), extract) }
func BenchmarkExtract_Large(b *testing.B)    { harness.Extract(b, harness.PDFLarge(b), extract) }
func BenchmarkExtract_Minimum(b *testing.B)  { harness.Extract(b, harness.PDFMinimum(b), extract) }
func BenchmarkExtract_Extended(b *testing.B) { harness.Extract(b, harness.PDFExtended(b), extract) }

func TestSurvey(t *testing.T) { harness.SurveyExtract(t, extract) }

// ---------- Embedding: an incremental update written with the low-level API ----------

// The typed layer (file.Specification, Catalog.AF) writes /AFRelationship and
// the catalog's /AF only into a PDF 2.0 file, while the hosts, PDF/A-3
// documents, are PDF 1.7. The recipe therefore writes the dictionaries itself:
// the embedded file stream, the file specification, the EmbeddedFiles name
// tree, /AF and a new XMP packet (the same one as the pdfcpu recipe), then
// replaces the catalog, in an update appended to a copy of the host.

const xmpTpl = `<?xpacket begin="" id="W5M0MpCehiHzreSzNTczkc9d"?>
<x:xmpmeta xmlns:x="adobe:ns:meta/"><rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">
<rdf:Description rdf:about="" xmlns:pdfaid="http://www.aiim.org/pdfa/ns/id/"><pdfaid:part>3</pdfaid:part><pdfaid:conformance>B</pdfaid:conformance></rdf:Description>
<rdf:Description rdf:about="" xmlns:fx="urn:factur-x:pdfa:CrossIndustryDocument:invoice:1p0#"><fx:DocumentType>INVOICE</fx:DocumentType><fx:DocumentFileName>factur-x.xml</fx:DocumentFileName><fx:Version>1.0</fx:Version><fx:ConformanceLevel>EN 16931</fx:ConformanceLevel></rdf:Description>
<rdf:Description rdf:about="" xmlns:pdfaExtension="http://www.aiim.org/pdfa/ns/extension/" xmlns:pdfaSchema="http://www.aiim.org/pdfa/ns/schema#" xmlns:pdfaProperty="http://www.aiim.org/pdfa/ns/property#"><pdfaExtension:schemas><rdf:Bag><rdf:li rdf:parseType="Resource"><pdfaSchema:schema>Factur-X PDFA Extension Schema</pdfaSchema:schema><pdfaSchema:namespaceURI>urn:factur-x:pdfa:CrossIndustryDocument:invoice:1p0#</pdfaSchema:namespaceURI><pdfaSchema:prefix>fx</pdfaSchema:prefix></rdf:li></rdf:Bag></pdfaExtension:schemas></rdf:Description>
</rdf:RDF></x:xmpmeta><?xpacket end="w"?>`

func embed(host, xml []byte) ([]byte, error) {
	var out bytes.Buffer
	w, err := pdf.NewUpdaterTo(bytes.NewReader(host), int64(len(host)), &out, nil)
	if err != nil {
		return nil, err
	}
	c := pdf.NewCursor(w)
	rootRef, ok := w.GetMeta().Trailer["Root"].(pdf.Reference)
	if !ok {
		return nil, errors.New("trailer /Root is not a reference")
	}
	cat, err := c.Dict(rootRef)
	if err != nil {
		return nil, err
	}
	cat = maps.Clone(cat)

	efRef := w.Alloc()
	s, err := w.OpenEmbeddedFileStream(efRef, pdf.Dict{
		"Type":    pdf.Name("EmbeddedFile"),
		"Subtype": pdf.Name("text/xml"),
		"Params":  pdf.Dict{"Size": pdf.Integer(len(xml)), "ModDate": pdf.Date(time.Now())},
	}, pdf.FilterCompress{})
	if err != nil {
		return nil, err
	}
	if _, err := s.Write(xml); err != nil {
		return nil, err
	}
	if err := s.Close(); err != nil {
		return nil, err
	}

	fsRef := w.Alloc()
	err = w.Put(fsRef, pdf.Dict{
		"Type":           pdf.Name("Filespec"),
		"F":              pdf.String("factur-x.xml"),
		"UF":             pdf.String("factur-x.xml"),
		"Desc":           pdf.String("Factur-X invoice"),
		"AFRelationship": pdf.Name("Alternative"),
		"EF":             pdf.Dict{"F": efRef, "UF": efRef},
	})
	if err != nil {
		return nil, err
	}
	tree, err := nametree.WriteMap(w, map[pdf.Name]pdf.Object{"factur-x.xml": fsRef})
	if err != nil {
		return nil, err
	}
	names, err := c.Dict(cat["Names"])
	if err != nil {
		return nil, err
	}
	names = maps.Clone(names)
	if names == nil {
		names = pdf.Dict{}
	}
	names["EmbeddedFiles"] = tree
	cat["Names"] = names
	cat["AF"] = pdf.Array{fsRef}

	mdRef := w.Alloc()
	md, err := w.OpenStream(mdRef, pdf.Dict{"Type": pdf.Name("Metadata"), "Subtype": pdf.Name("XML")})
	if err != nil {
		return nil, err
	}
	if _, err := md.Write([]byte(xmpTpl)); err != nil {
		return nil, err
	}
	if err := md.Close(); err != nil {
		return nil, err
	}
	cat["Metadata"] = mdRef

	if err := w.Put(rootRef, cat); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func TestEmbedRoundTrip(t *testing.T) {
	x := harness.XMLSmall(t)
	for _, host := range []harness.Sample{harness.HostPDF(t), harness.HostPDFClassic(t)} {
		t.Run(host.Name, func(t *testing.T) {
			out, err := embed(host.Data, x.Data)
			if err != nil {
				t.Fatal(err)
			}
			back, err := extract(out)
			if err != nil || !bytes.Equal(back, x.Data) {
				t.Fatalf("round trip failed: %v", err)
			}
			t.Logf("%s: %d bytes in, %d bytes out", host.Name, len(host.Data), len(out))
		})
	}
}

func BenchmarkEmbed_Small(b *testing.B) {
	harness.Embed(b, harness.HostPDF(b), harness.XMLSmall(b), embed, extract)
}
