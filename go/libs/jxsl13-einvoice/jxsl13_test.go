package jxsl13bench

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/jxsl13/einvoice"
	"github.com/jxsl13/einvoice/validator"
	"github.com/ritoon/invoice-bench/go/harness"
	pdf "github.com/speedata/pdfdisassembler"
)

// jxsl13/einvoice, like speedata/einvoice it forks, has no exported PDF
// extraction: we reproduce its CLI (cmd/einvoice/pdf.go, extractXMLFromPDF)
// on top of github.com/speedata/pdfdisassembler, at the version the library
// requires. Known invoice names first, in the CLI's order, then any .xml.
var knownInvoiceXMLNames = []string{"factur-x.xml", "ZUGFeRD-invoice.xml", "zugferd-invoice.xml", "xrechnung.xml"}

func extract(data []byte) ([]byte, error) {
	r, err := pdf.Open(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	files := r.EmbeddedFiles()
	if len(files) == 0 {
		return nil, errors.New("no embedded files")
	}
	for _, name := range knownInvoiceXMLNames {
		for _, f := range files {
			if f.Name == name {
				if x, err := content(f.Spec); err == nil {
					return x, nil
				}
			}
		}
	}
	for _, f := range files {
		if strings.HasSuffix(strings.ToLower(f.Name), ".xml") {
			if x, err := content(f.Spec); err == nil {
				return x, nil
			}
		}
	}
	return nil, errors.New("no invoice xml")
}

func content(spec *pdf.Dict) ([]byte, error) {
	ef, ok := spec.Dict("EF")
	if !ok {
		return nil, errors.New("no /EF")
	}
	for _, key := range []string{"F", "UF"} {
		if s, ok := ef.Stream(key); ok {
			return s.Content()
		}
	}
	return nil, errors.New("no embedded file stream")
}

func parse(x []byte) (*einvoice.Invoice, error) { return einvoice.ParseReader(bytes.NewReader(x)) }

// check is the library's most complete offline validation, through the
// bounded API of package validator. The XRechnung 3.0.2 rule pack (embedded
// CII D16B / UBL 2.1 schemas, EN 16931, the PEPPOL rules XRechnung applies,
// BR-DE) only admits XRechnung 3.0 documents: for any other profile it
// returns ErrorUnsupportedProfile, after its schema check, and the document is
// validated again with the default pack (bootstrap-0: EN 16931 rules, no
// schema), which admits EN 16931 and XRechnung 3.0 only. Extension and CVD
// documents are refused by both. Inputs above the hard ceilings (5 MB, a
// 1 MB text node...) are refused with ErrorResourceLimit.
func check(x []byte) (validator.Result, error) {
	ctx := context.Background()
	r, err := validator.Validate(ctx, bytes.NewReader(x), validator.Options{RulePack: validator.RulePackXRechnung302})
	var ve *validator.Error
	if errors.As(err, &ve) && ve.Kind == validator.ErrorUnsupportedProfile {
		r, err = validator.Validate(ctx, bytes.NewReader(x), validator.Options{})
	}
	return r, err
}

// findings returns the number of errors and their rule identifiers. The
// library also rejects an invoice on three warnings (CII-SR-452 to 454, as
// KoSIT does): a rejection without any error counts as one error, reported
// under the identifiers of the warnings.
func findings(r validator.Result) (int, []string) {
	var rules, warnings []string
	for _, f := range r.Findings {
		switch f.Severity {
		case validator.SeverityError:
			rules = append(rules, f.RuleID)
		case validator.SeverityWarning:
			warnings = append(warnings, f.RuleID)
		}
	}
	if !r.Accepted && len(rules) == 0 {
		return 1, warnings
	}
	return len(rules), rules
}

func validate(x []byte) (int, error) {
	r, err := check(x)
	if err != nil {
		return 0, err
	}
	n, _ := findings(r)
	return n, nil
}

func BenchmarkExtract_Small(b *testing.B)       { harness.Extract(b, harness.PDFSmall(b), extract) }
func BenchmarkExtract_Large(b *testing.B)       { harness.Extract(b, harness.PDFLarge(b), extract) }
func BenchmarkExtract_Minimum(b *testing.B)     { harness.Extract(b, harness.PDFMinimum(b), extract) }
func BenchmarkExtract_Extended(b *testing.B)    { harness.Extract(b, harness.PDFExtended(b), extract) }
func BenchmarkParse_Small(b *testing.B)         { harness.Bytes(b, harness.XMLSmall(b), parse) }
func BenchmarkParse_Lines(b *testing.B)         { harness.Bytes(b, harness.XMLLines(b), parse) }
func BenchmarkParse_Large(b *testing.B)         { harness.Bytes(b, harness.XMLLarge(b), parse) }
func BenchmarkParseValidate_Small(b *testing.B) { harness.Bytes(b, harness.XMLSmall(b), validate) }
func BenchmarkParseValidate_Lines(b *testing.B) { harness.Bytes(b, harness.XMLLines(b), validate) }
func BenchmarkParseValidate_Large(b *testing.B) { harness.Bytes(b, harness.XMLLarge(b), validate) }

// benchWrite reuses one buffer, as the speedata module does.
func benchWrite(b *testing.B, s harness.Sample) {
	var buf bytes.Buffer
	harness.Write(b, s, parse, func(inv *einvoice.Invoice) ([]byte, error) {
		buf.Reset()
		err := inv.Write(&buf)
		return buf.Bytes(), err
	})
}

func BenchmarkWrite_Small(b *testing.B) { benchWrite(b, harness.XMLSmall(b)) }
func BenchmarkWrite_Lines(b *testing.B) { benchWrite(b, harness.XMLLines(b)) }

func TestSurvey(t *testing.T) {
	harness.SurveyValidate(t, validate)
	harness.SurveyParse(t, parse)
	harness.SurveyExtract(t, extract)
}

// TestCases validates the conformance cases (../../../cases) for the
// confidence scores: run by ./run.sh cases, which sets CASES_OUT.
func TestCases(t *testing.T) {
	note := fmt.Sprintf("validator.Validate, rule pack %s, then the default pack %s for the profiles it refuses: errors (XSD when the schema rejects)", validator.RulePackXRechnung302, validator.RulePackBootstrap)
	harness.Cases(t, "jxsl13-einvoice", "github.com/jxsl13/einvoice", note, func(x []byte) (int, []string, error) {
		r, err := check(x)
		if err != nil {
			return 0, nil, err
		}
		n, rules := findings(r)
		return n, rules, nil
	})
}
